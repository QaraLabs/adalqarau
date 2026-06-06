package export

import (
	"encoding/json"
	"fmt"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/region"
	shared "github.com/QaraLabs/adalqarau/src/backend/internal/pb/shared/v1"
	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/unload_excel/v1"
)

type GetIndicatorFilter struct {
	Page            int32          `json:"page"`
	Limit           int32          `json:"limit"`
	Offset          int32          `json:"offset"`
	SortCriteria    []string       `json:"sortCriteria"`
	IsFetchAll      bool           `json:"isFetchAll"` // Fetch all data if true, otherwise use pagination with Page, Offset, Limit and SortCriteria
	SearchText      SortOption     `json:"searchText"`
	Regions         region.Regions `json:"regions"`
	Year            int32          `json:"year"`
	FaktTradeMethod string         `json:"faktTradeMethod"`
	Hidden          bool           `json:"hidden"`
	// Status filters by indicator status (0=all, 1=IN_REVIEW, 2=IN_PROGRESS, 3=DONE, 4=CANCELLED).
	// When set to a non-zero value, overrides the Hidden flag behavior.
	Status int32 `json:"status"`
	// FilterBINs filters by specific participant BINs (used for FrequentCobidders).
	FilterBINs []string `json:"filterBINs,omitempty"`
	// ParticipantCount determines the number of participants (2, 3, or 4) for FrequentCobidders.
	// Default: 2 (pairs).
	ParticipantCount int32 `json:"participantCount,omitempty"`
	// YearFilterMode controls how the Year field is interpreted for queries.
	// 0 (default): Year=0 means no filter (all years), Year>0 filters by specific year.
	// YearFilterModeAllTimeOnly: Query only year=0 records (all-time aggregated).
	// YearFilterModeYearlyOnly: Query only year>0 records (all yearly data).
	YearFilterMode YearFilterMode `json:"yearFilterMode,omitempty"`
	// TruCode filters by TRU code prefix (goods/works/services code).
	TruCode string `json:"truCode,omitempty"`
}

// YearFilterMode defines how to interpret the Year filter.
type YearFilterMode int32

const (
	// YearFilterModeDefault uses standard behavior: Year=0 means no filter, Year>0 filters specific year.
	YearFilterModeDefault YearFilterMode = iota
	// YearFilterModeAllTimeOnly queries only records with year=0 (all-time aggregated).
	YearFilterModeAllTimeOnly
	// YearFilterModeYearlyOnly queries only records with year>0 (all yearly data).
	YearFilterModeYearlyOnly
)

func (f *GetIndicatorFilter) ToProto() *pb.Request {
	return &pb.Request{
		Page:       f.Page,
		Limit:      f.Limit,
		IsFetchAll: f.IsFetchAll,
		SearchText: &shared.SortOptions{
			Customer: f.SearchText.Customer,
			Supplier: f.SearchText.Supplier,
			Id:       f.SearchText.ID,
		},
	}
}

func (f *GetIndicatorFilter) ToJSONB() ([]byte, error) {
	const op = "export.GetIndicatorFilter.ToJSONB"

	data, err := json.Marshal(f)
	if err != nil {
		return nil, fmt.Errorf("%s: marshal: %w", op, err)
	}

	return data, nil
}

type SortOption struct {
	Customer string `json:"customer"`
	Supplier string `json:"supplier"`
	ID       string `json:"id"`
}

func (s SortOption) IsEmpty() bool {
	return s.Customer == "" && s.Supplier == "" && s.ID == ""
}
