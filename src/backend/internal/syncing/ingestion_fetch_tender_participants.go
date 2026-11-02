package syncing

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/contract"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/syncpipeline"
	"github.com/samber/lo"
)

const (
	// trdAppQueryLimit is the maximum number of tender participants to fetch per request.
	trdAppQueryLimit = 200
)

func (s *IngestionService) FetchAndSaveTenderParticipantsByTrdBuyID(
	ctx context.Context,
	trdBuyID int64,
) error {
	if trdBuyID <= 0 {
		return nil
	}
	if s.procurementClient == nil {
		return errors.New("procurement client is not configured")
	}

	participants, err := s.procurementClient.FetchTenderParticipants(
		ctx,
		trdBuyID,
		trdAppQueryLimit,
	)
	if err != nil {
		return fmt.Errorf("fetch tender participants: %w", err)
	}
	enrichedParticipants := s.enrichTenderParticipants(participants)
	if err = s.markedIngestion(ctx, func() error {
		return s.facts.IngestTenderParticipants(ctx, trdBuyID, enrichedParticipants)
	}); err != nil {
		return fmt.Errorf("save tender participants: %w", err)
	}

	return nil
}

// collectUniqueTrdBuyIDs collects unique trdBuyIds from contracts.
func (s *IngestionService) collectUniqueTrdBuyIDs(contracts []contract.Contract) []int64 {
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

func collectTenderObservations(contracts []contract.Contract) []syncpipeline.TenderObservation {
	observed := make(map[int64]time.Time)
	order := make([]int64, 0)
	for _, item := range contracts {
		if item.TrdBuyID <= 0 {
			continue
		}
		current, exists := observed[item.TrdBuyID]
		if !exists {
			order = append(order, item.TrdBuyID)
			observed[item.TrdBuyID] = time.Time{}
		}
		if updatedAt, ok := contract.ParseOWSTime(item.LastUpdateDate); ok && updatedAt.After(current) {
			observed[item.TrdBuyID] = updatedAt
		}
	}

	result := make([]syncpipeline.TenderObservation, 0, len(order))
	for _, trdBuyID := range order {
		result = append(result, syncpipeline.TenderObservation{
			TrdBuyID: trdBuyID, ObservedAt: observed[trdBuyID],
		})
	}
	return result
}

// enrichTenderParticipants enriches participants with resolved BINs.
func (s *IngestionService) enrichTenderParticipants(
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
func (s *IngestionService) resolveTenderParticipantBIN(p contract.TenderParticipant) string {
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
