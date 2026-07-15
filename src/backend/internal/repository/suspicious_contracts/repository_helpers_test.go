package suspiciouscontracts

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	model "github.com/QaraLabs/adalqarau/src/backend/internal/model/suspicious_contracts"
	"github.com/jackc/pgx/v5/pgtype"
)

func TestCandidateMappersMatch(t *testing.T) {
	updatedAt := time.Date(2026, time.July, 15, 10, 0, 0, 0, time.UTC)
	withPartnership := db.ListSuspiciousRecalcCandidatesWithPartnershipRow{
		ID: 1, ContractNumber: "C-1", TrdBuyID: 2, CustomerBin: "customer",
		SupplierBin: "supplier", ContractSum: 3, FaktSum: 4, StatusID: 5,
		LastUpdateDate:   pgtype.Timestamptz{Time: updatedAt, Valid: true},
		ParticipantCount: 6, SiblingsCount: 7, Concentration: 8, EventsCount: 9,
	}
	withoutPartnership := db.ListSuspiciousRecalcCandidatesWithoutPartnershipRow{
		ID: 1, ContractNumber: "C-1", TrdBuyID: 2, CustomerBin: "customer",
		SupplierBin: "supplier", ContractSum: 3, FaktSum: 4, StatusID: 5,
		LastUpdateDate:   pgtype.Timestamptz{Time: updatedAt, Valid: true},
		ParticipantCount: 6, SiblingsCount: 7, Concentration: 8, EventsCount: 9,
	}

	gotWith := mapPartnershipCandidate(withPartnership)
	gotWithout := mapNonPartnershipCandidate(withoutPartnership)
	if gotWith != gotWithout {
		t.Fatalf("candidate mappings differ: with=%+v without=%+v", gotWith, gotWithout)
	}
}

func TestBuildListContractsParams(t *testing.T) {
	regionID := 12
	contractID := int64(13)
	minScore := 14
	from := time.Date(2026, time.July, 1, 0, 0, 0, 0, time.UTC)
	to := from.Add(24 * time.Hour)
	filter := model.ListFilter{
		ContractID: &contractID, Page: 3, PageSize: 200, RegionID: &regionID,
		AllowedRegionIDs: []int64{1, 2}, FromDate: &from, ToDate: &to,
		MinScore: &minScore, RiskLevel: "HIGH", CustomerBIN: "customer",
		SupplierBIN: "supplier", FaktTradeMethod: "method", StatusIDs: []int64{4},
		SortBy: "score", SortOrder: "aSc",
	}

	params, pageSize, offset := buildListContractsParams(filter, []int64{5}, []int64{6})
	if pageSize != maxPageSize || offset != 2*maxPageSize {
		t.Fatalf("unexpected pagination: pageSize=%d offset=%d", pageSize, offset)
	}
	if params.LimitCount != maxPageSize+1 || params.OffsetCount != int32(offset) {
		t.Fatalf("sentinel pagination not preserved: %+v", params)
	}
	if params.RegionID == nil || *params.RegionID != int64(regionID) ||
		params.MinScore == nil || *params.MinScore != int32(minScore) ||
		params.RiskLevel == nil || *params.RiskLevel != "high" {
		t.Fatalf("optional numeric filters not mapped: %+v", params)
	}
	if !params.FromDate.Valid || params.FromDate.Time != from || !params.ToDate.Valid || params.ToDate.Time != to {
		t.Fatalf("date filters not mapped: %+v", params)
	}
	if params.CustomerBin == nil || *params.CustomerBin != filter.CustomerBIN ||
		params.SupplierBin == nil || *params.SupplierBin != filter.SupplierBIN ||
		params.FaktTradeMethod == nil || *params.FaktTradeMethod != filter.FaktTradeMethod {
		t.Fatalf("string filters not mapped: %+v", params)
	}
	if !params.UsePreventive || !params.UseStatusFilter || !params.UseAllowedRegions || !params.SortAscending {
		t.Fatalf("filter flags not mapped: %+v", params)
	}
}

func TestBuildListContractsParamsDefaults(t *testing.T) {
	params, pageSize, offset := buildListContractsParams(model.ListFilter{}, nil, nil)
	if pageSize != defaultPageSize || offset != 0 || params.LimitCount != defaultPageSize+1 {
		t.Fatalf("unexpected defaults: pageSize=%d offset=%d params=%+v", pageSize, offset, params)
	}
	if params.UsePreventive || params.UseStatusFilter || params.UseAllowedRegions || params.SortAscending {
		t.Fatalf("unexpected default flags: %+v", params)
	}
}

func TestDecodeSuspiciousContractRowAttributesJSONErrors(t *testing.T) {
	valid := []byte("[]")
	tests := []struct {
		name   string
		field  string
		mutate func(*db.ListSuspiciousContractsRow)
	}{
		{"participants", "decode participants", func(row *db.ListSuspiciousContractsRow) { row.Participants = []byte("{") }},
		{"top reasons", "decode top reasons", func(row *db.ListSuspiciousContractsRow) { row.TopReasons = []byte("{") }},
		{"breakdown", "decode breakdown", func(row *db.ListSuspiciousContractsRow) { row.FactorBreakdown = []byte("{") }},
		{"verdict history", "decode verdict history", func(row *db.ListSuspiciousContractsRow) { row.VerdictHistory = []byte("{") }},
		{"feedback", "decode feedback", func(row *db.ListSuspiciousContractsRow) { row.IndicatorFeedback = []byte("{") }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			row := db.ListSuspiciousContractsRow{
				Participants: valid, TopReasons: valid, FactorBreakdown: valid,
				VerdictHistory: valid, IndicatorFeedback: valid,
			}
			tt.mutate(&row)
			_, err := decodeSuspiciousContractRow(row)
			if err == nil || !strings.Contains(err.Error(), tt.field) {
				t.Fatalf("expected attributed %q error, got %v", tt.field, err)
			}
		})
	}
}

func TestFinalizeRecalculationCleanupAndCheckpointOrder(t *testing.T) {
	tests := []struct {
		name       string
		preventive []int64
		final      []int64
		wantCalls  []string
	}{
		{name: "preventive cleanup wins", preventive: []int64{1}, final: []int64{2}, wantCalls: []string{"preventive", "checkpoint"}},
		{name: "final cleanup without preventive statuses", final: []int64{2}, wantCalls: []string{"final", "checkpoint"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			calls := make([]string, 0, 2)
			queries := &finalizeQueriesStub{
				preventive: func(context.Context, []int64) error {
					calls = append(calls, "preventive")
					return nil
				},
				final: func(context.Context, []int64) error {
					calls = append(calls, "final")
					return nil
				},
				checkpoint: func(context.Context, db.UpsertSuspiciousCronInfoParams) error {
					calls = append(calls, "checkpoint")
					return nil
				},
			}
			if err := finalizeRecalculation(context.Background(), queries, tt.preventive, tt.final); err != nil {
				t.Fatalf("finalize: %v", err)
			}
			if strings.Join(calls, ",") != strings.Join(tt.wantCalls, ",") {
				t.Fatalf("unexpected call order: got %v want %v", calls, tt.wantCalls)
			}
		})
	}
}

type finalizeQueriesStub struct {
	Queries
	preventive func(context.Context, []int64) error
	final      func(context.Context, []int64) error
	checkpoint func(context.Context, db.UpsertSuspiciousCronInfoParams) error
}

func (s *finalizeQueriesStub) DeleteSuspiciousScoresOutsidePreventiveStatuses(ctx context.Context, ids []int64) error {
	return s.preventive(ctx, ids)
}

func (s *finalizeQueriesStub) DeleteSuspiciousScoresInFinalStatuses(ctx context.Context, ids []int64) error {
	return s.final(ctx, ids)
}

func (s *finalizeQueriesStub) UpsertSuspiciousCronInfo(ctx context.Context, params db.UpsertSuspiciousCronInfoParams) error {
	return s.checkpoint(ctx, params)
}

func TestDecodeSuspiciousContractRowMapsVerdictTimestamp(t *testing.T) {
	updatedAt := time.Date(2026, time.July, 15, 11, 0, 0, 0, time.UTC)
	valid := []byte("[]")
	row := db.ListSuspiciousContractsRow{
		ID: 42, ContractVerdict: "resolved",
		VerdictUpdatedAt: pgtype.Timestamptz{Time: updatedAt, Valid: true},
		Participants:     valid, TopReasons: valid, FactorBreakdown: valid,
		VerdictHistory: valid, IndicatorFeedback: valid,
	}
	item, err := decodeSuspiciousContractRow(row)
	if err != nil {
		t.Fatalf("decode valid row: %v", err)
	}
	if item.ContractID != row.ID || item.ContractVerdict != model.ContractVerdictDone {
		t.Fatalf("unexpected mapped row: %+v", item)
	}
	if item.VerdictUpdatedAt == nil || !item.VerdictUpdatedAt.Equal(updatedAt) {
		t.Fatalf("verdict timestamp not mapped: %+v", item.VerdictUpdatedAt)
	}
}
