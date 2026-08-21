package export

import (
	"encoding/json"
	"fmt"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/region"
	anomalousprices "github.com/QaraLabs/adalqarau/src/backend/internal/pb/anomalous_prices/v1"
	shared "github.com/QaraLabs/adalqarau/src/backend/internal/pb/shared/v1"
	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/unload_excel/v1"
)

type GetIndicatorFilter struct {
	Page            int32                `json:"page"`
	Limit           int32                `json:"limit"`
	Offset          int32                `json:"offset"`
	SortCriteria    []string             `json:"sortCriteria"`
	Sort            *shared.SortCriteria `json:"sort,omitempty"`
	IsFetchAll      bool                 `json:"isFetchAll"` // Fetch all data if true, otherwise use pagination with Page, Offset, Limit and SortCriteria
	SearchText      SortOption           `json:"searchText"`
	Regions         region.Regions       `json:"regions"`
	Year            int32                `json:"year"`
	FaktTradeMethod string               `json:"faktTradeMethod"`
	Years           []int32              `json:"years,omitempty"`
	Months          []int32              `json:"months,omitempty"`
	TradeMethods    []string             `json:"tradeMethods,omitempty"`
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
	TruCode string `json:"truCode,omitempty"`
}

func (f *GetIndicatorFilter) ToProto() *pb.Request {
	regions := make([]shared.Region, 0, len(f.Regions))
	for _, value := range f.Regions {
		regions = append(regions, shared.Region(value))
	}
	years := append([]int32(nil), f.Years...)
	if len(years) == 0 && f.Year > 0 {
		years = []int32{f.Year}
	}
	tradeMethods := append([]string(nil), f.TradeMethods...)
	if len(tradeMethods) == 0 && f.FaktTradeMethod != "" {
		tradeMethods = []string{f.FaktTradeMethod}
	}
	return &pb.Request{
		IsFetchAll: f.IsFetchAll,
		Sort:       f.Sort,
		Pagination: &shared.PaginationRequest{Page: f.Page, Limit: f.Limit},
		CommonFilters: &shared.CommonFilters{
			Years: years, Months: append([]int32(nil), f.Months...), Regions: regions, TradeMethods: tradeMethods,
			Search: &shared.SearchFilter{
				Customer: f.SearchText.Customer, CustomerBin: f.SearchText.CustomerBIN,
				Supplier: f.SearchText.Supplier, SupplierBin: f.SearchText.SupplierBIN,
				Id: f.SearchText.ID, ContractId: f.SearchText.ContractID, TenderId: f.SearchText.TenderID,
			},
		},
		TruCode:                 f.TruCode,
		ParticipantCount:        f.ParticipantCount,
		ParticipantBins:         append([]string(nil), f.FilterBINs...),
		MinimumJointTenderCount: f.MinimumJointTenderCount,
		DeviationType:           anomalousprices.DeviationType(f.DeviationType),
		MinDeviation:            f.MinDeviation,
		MaxDeviation:            f.MaxDeviation,
		MinRiskScore:            f.MinRiskScore,
		MaxRiskScore:            f.MaxRiskScore,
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
