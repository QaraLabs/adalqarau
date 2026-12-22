package export

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/region"
)

type GetIndicatorFilter struct {
	ExactID      *int64         `json:"exactId,omitempty"`
	Page         int32          `json:"page"`
	Limit        int32          `json:"limit"`
	Offset       int32          `json:"offset"`
	SortCriteria []string       `json:"sortCriteria"`
	Sort         *SortCriteria  `json:"sort,omitempty"`
	IsFetchAll   bool           `json:"isFetchAll"` // Fetch all data if true, otherwise use pagination with Page, Offset, Limit and SortCriteria
	SearchText   SortOption     `json:"searchText"`
	Regions      region.Regions `json:"regions"`
	Years        []int32        `json:"years,omitempty"`
	Months       []int32        `json:"months,omitempty"`
	TradeMethods []string       `json:"tradeMethods,omitempty"`
	// FilterBINs filters by specific participant BINs (used for FrequentCobidders).
	FilterBINs []string `json:"filterBINs,omitempty"`
	// ParticipantCount determines the number of participants (2, 3, or 4) for FrequentCobidders.
	// Default: 2 (pairs).
	ParticipantCount        int32    `json:"participantCount,omitempty"`
	MinimumJointTenderCount int32    `json:"minimumJointTenderCount,omitempty"`
	DeviationType           int32    `json:"deviationType,omitempty"`
	MinDeviation            *float64 `json:"minDeviation,omitempty"`
	MaxDeviation            *float64 `json:"maxDeviation,omitempty"`
	MinRiskScore            *float64 `json:"minRiskScore,omitempty"`
	MaxRiskScore            *float64 `json:"maxRiskScore,omitempty"`
	// TruCode filters by TRU code prefix (goods/works/services code).
	TruCode             string     `json:"truCode,omitempty"`
	SuspiciousFromDate  *time.Time `json:"suspiciousFromDate,omitempty"`
	SuspiciousToDate    *time.Time `json:"suspiciousToDate,omitempty"`
	SuspiciousStatusIDs []int64    `json:"suspiciousStatusIds,omitempty"`
	// SuspiciousRiskLevel is low, medium, or high; empty for every contract.
	SuspiciousRiskLevel string `json:"suspiciousRiskLevel,omitempty"`
	// ForWorkbook marks a read for an export, which shows more of a row than a page.
	ForWorkbook bool `json:"-"`
}

func (f *GetIndicatorFilter) ToJSONB() ([]byte, error) {
	data, err := json.Marshal(f)
	if err != nil {
		return nil, fmt.Errorf("marshal: %w", err)
	}

	return data, nil
}

// UnmarshalJSON reads a filter persisted in unload_requests.request. Rows stored
// by earlier releases may hold only the "year" and "faktTradeMethod" keys, which
// apply when the matching plural key is absent. They are never written again.
func (f *GetIndicatorFilter) UnmarshalJSON(data []byte) error {
	type filter GetIndicatorFilter
	stored := struct {
		*filter
		Year            int32  `json:"year"`
		FaktTradeMethod string `json:"faktTradeMethod"`
	}{filter: (*filter)(f)}
	if err := json.Unmarshal(data, &stored); err != nil {
		return fmt.Errorf("unmarshal: %w", err)
	}

	if len(f.Years) == 0 && stored.Year > 0 {
		f.Years = []int32{stored.Year}
	}
	if len(f.TradeMethods) == 0 && stored.FaktTradeMethod != "" {
		f.TradeMethods = []string{stored.FaktTradeMethod}
	}

	return nil
}

type SortOption struct {
	Customer    string `json:"customer"`
	CustomerBIN string `json:"customerBin"`
	Supplier    string `json:"supplier"`
	SupplierBIN string `json:"supplierBin"`
	ID          string `json:"id"`
	ContractID  string `json:"contractId"`
	TenderID    string `json:"tenderId"`
}

func (s SortOption) IsEmpty() bool {
	return s.Customer == "" && s.CustomerBIN == "" && s.Supplier == "" &&
		s.SupplierBIN == "" && s.ID == "" && s.ContractID == "" && s.TenderID == ""
}
