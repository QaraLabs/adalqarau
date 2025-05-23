package models

import "encoding/json"

type GetIndicatorFilter struct {
	Page            int32      `json:"page"`
	Limit           int32      `json:"limit"`
	Offset          int32      `json:"offset"`
	SortCriteria    []string   `json:"sortCriteria"`
	IsFetchAll      bool       `json:"isFetchAll"` // Fetch all data if true, otherwise use pagination with Page, Offset, Limit and SortCriteria
	SearchText      SortOption `json:"searchText"`
	Regions         []int32    `json:"regions"`
	Year            int32      `json:"year"`
	FaktTradeMethod string     `json:"faktTradeMethod"`
	Hidden          bool       `json:"hidden"`
}

func (f GetIndicatorFilter) ToJSONB() ([]byte, error) {
	return json.Marshal(f)
}

type SortOption struct {
	Customer string `json:"customer"`
	Supplier string `json:"supplier"`
	ID       string `json:"id"`
}

func (s SortOption) IsEmpty() bool {
	return s.Customer == "" && s.Supplier == "" && s.ID == ""
}
