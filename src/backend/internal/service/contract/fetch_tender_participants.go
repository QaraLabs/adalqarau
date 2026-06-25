package contract

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/QaraLabs/adalqarau/src/backend/config"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/contract"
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
		return nil, fmt.Errorf("fetch tender participants: %w", err)
	}

	// Set trdBuyID for all participants
	for i := range respData.TrdApp {
		respData.TrdApp[i].TrdBuyID = trdBuyID
	}

	return respData.TrdApp, nil
}

func (s *Service) FetchAndSaveTenderParticipantsByTrdBuyID(
	ctx context.Context,
	cfg config.Config,
	trdBuyID int64,
) error {
	const op = "contract.Service.FetchAndSaveTenderParticipantsByTrdBuyID"

	participants, err := s.queryTenderParticipants(ctx, cfg, trdBuyID)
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

type tenderParticipantJSONRow struct {
	ID               int64  `json:"id"`
	TrdBuyID         int64  `json:"trd_buy_id"`
	SupplierID       int64  `json:"supplier_id"`
	SupplierBIN      string `json:"supplier_bin"`
	SupplierName     string `json:"supplier_name"`
	SupplierFullName string `json:"supplier_full_name"`
	DateApply        string `json:"date_apply"`
}

func (s *Service) upsertTenderParticipants(
	ctx context.Context,
	participants []contract.TenderParticipant,
) error {
	if len(participants) == 0 {
		return nil
	}

	rows := make([]tenderParticipantJSONRow, 0, len(participants))
	for _, participant := range participants {
		rows = append(rows, tenderParticipantJSONRow{
			ID:               participant.ID,
			TrdBuyID:         participant.TrdBuyID,
			SupplierID:       participant.SupplierID,
			SupplierBIN:      participant.SupplierBIN,
			SupplierName:     participant.SupplierName,
			SupplierFullName: participant.SupplierFullName,
			DateApply:        participant.DateApply,
		})
	}

	payload, err := json.Marshal(rows)
	if err != nil {
		return fmt.Errorf("marshal tender participants: %w", err)
	}
	return s.queries.UpsertTenderParticipantsFromJSON(ctx, string(payload))
}
