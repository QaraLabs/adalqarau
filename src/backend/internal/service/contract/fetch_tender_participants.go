package contract

import (
	"context"
	"fmt"
	"strings"

	"github.com/QaraLabs/adalqarau/src/backend/config"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/contract"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/logger"
	"github.com/machinebox/graphql"
	"github.com/samber/lo"
)

const (
	// trdAppQueryLimit is the maximum number of tender participants to fetch per request.
	trdAppQueryLimit = 200
)

// queryTenderParticipants fetches tender participants for a given trdBuyId.
func (s *Service) queryTenderParticipants(
	ctx context.Context,
	cfg config.Config,
	trdBuyID int64,
) ([]contract.TenderParticipant, error) {
	if trdBuyID <= 0 {
		return nil, nil
	}

	client := graphql.NewClient(cfg.Api.BaseUrl + "/v3/graphql")

	req := graphql.NewRequest(trdAppQuery)
	req.Var("buyId", trdBuyID)
	req.Var("limit", trdAppQueryLimit)

	req.Header.Set("Authorization", "Bearer "+cfg.Api.Token)
	req.Header.Set("Content-Type", "application/json")

	var respData contract.TrdAppResponse
	if err := client.Run(ctx, req, &respData); err != nil {
		return nil, fmt.Errorf("failed to fetch tender participants: %w", err)
	}

	// Set trdBuyID for all participants
	for i := range respData.TrdApp {
		respData.TrdApp[i].TrdBuyID = trdBuyID
	}

	return respData.TrdApp, nil
}

// fetchAndSaveTenderParticipants fetches and saves tender participants for contracts.
func (s *Service) fetchAndSaveTenderParticipants(
	ctx context.Context,
	cfg config.Config,
	contracts []contract.Contract,
) error {
	// Collect unique trdBuyIds
	trdBuyIDs := s.collectUniqueTrdBuyIDs(contracts)
	if len(trdBuyIDs) == 0 {
		return nil
	}

	logger.Debug(ctx, "Fetching tender participants",
		logger.WithInt("unique_trd_buy_ids", len(trdBuyIDs)))

	// Fetch participants for each trdBuyId
	var allParticipants []contract.TenderParticipant
	for _, trdBuyID := range trdBuyIDs {
		participants, err := s.queryTenderParticipants(ctx, cfg, trdBuyID)
		if err != nil {
			logger.Warn(ctx, "Failed to fetch tender participants",
				logger.WithInt64("trd_buy_id", trdBuyID),
				logger.WithError(err))
			continue // Don't fail the whole batch, just log and continue
		}
		allParticipants = append(allParticipants, participants...)
	}

	if len(allParticipants) == 0 {
		return nil
	}

	// Enrich participants with resolved BINs
	enrichedParticipants := s.enrichTenderParticipants(allParticipants)

	// Save participants
	if err := s.repo.InsertTenderParticipants(ctx, enrichedParticipants); err != nil {
		return fmt.Errorf("failed to save tender participants: %w", err)
	}

	logger.Debug(ctx, "Saved tender participants",
		logger.WithInt("count", len(enrichedParticipants)))

	return nil
}

// collectUniqueTrdBuyIDs collects unique trdBuyIds from contracts.
func (s *Service) collectUniqueTrdBuyIDs(contracts []contract.Contract) []int64 {
	filtered := lo.Filter(contracts, func(c contract.Contract, _ int) bool {
		return c.TrdBuyID > 0
	})
	unique := lo.UniqBy(filtered, func(c contract.Contract) int64 {
		return c.TrdBuyID
	})
	return lo.Map(unique, func(c contract.Contract, _ int) int64 {
		return c.TrdBuyID
	})
}

// enrichTenderParticipants enriches participants with resolved BINs.
func (s *Service) enrichTenderParticipants(
	participants []contract.TenderParticipant,
) []contract.TenderParticipant {
	for i := range participants {
		// Resolve BIN from various sources
		participants[i].SupplierBIN = s.resolveTenderParticipantBIN(participants[i])

		// Resolve name
		if participants[i].SupplierName == "" {
			participants[i].SupplierName = participants[i].Supplier.NameRu
		}
		if participants[i].SupplierFullName == "" {
			participants[i].SupplierFullName = participants[i].Supplier.FullNameRu
		}
	}
	return participants
}

// resolveTenderParticipantBIN resolves BIN from various sources.
func (s *Service) resolveTenderParticipantBIN(p contract.TenderParticipant) string {
	bin := strings.TrimSpace(p.SupplierBIN)
	if bin != "" {
		return bin
	}

	bin = strings.TrimSpace(p.Supplier.BIN)
	if bin != "" {
		return bin
	}

	return strings.TrimSpace(p.Supplier.IIN)
}
