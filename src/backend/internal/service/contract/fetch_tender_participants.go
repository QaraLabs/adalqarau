package contract

import (
	"context"
	"fmt"
	"strings"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/contract"
	"github.com/samber/lo"
)

const (
	// trdAppQueryLimit is the maximum number of tender participants to fetch per request.
	trdAppQueryLimit = 200
)

func (s *Service) FetchAndSaveTenderParticipantsByTrdBuyID(
	ctx context.Context,
	trdBuyID int64,
) error {
	const op = "contract.Service.FetchAndSaveTenderParticipantsByTrdBuyID"

	if trdBuyID <= 0 {
		return nil
	}
	if s.procurementClient == nil {
		return fmt.Errorf("%s: procurement client is not configured", op)
	}

	participants, err := s.procurementClient.FetchTenderParticipants(
		ctx,
		trdBuyID,
		trdAppQueryLimit,
	)
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	if len(participants) == 0 {
		return nil
	}

	enrichedParticipants := s.enrichTenderParticipants(participants)
	if err = s.upsertTenderParticipants(ctx, enrichedParticipants); err != nil {
		return fmt.Errorf("%s: save tender participants: %w", op, err)
	}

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

func (s *Service) upsertTenderParticipants(
	ctx context.Context,
	participants []contract.TenderParticipant,
) error {
	if len(participants) == 0 {
		return nil
	}
	return s.repository.SaveTenderParticipants(ctx, participants)
}
