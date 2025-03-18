package models

import "encoding/json"

type GetIndicatorFilter struct {
	Page            int32
	Limit           int32
	Offset          int32
	SortCriteria    []string
	IsFetchAll      bool // Fetch all data if true, otherwise use pagination with Page, Offset, Limit and SortCriteria
	SearchText      SortOption
	Regions         []int32
	Year            int32
	FaktTradeMethod string
	Hidden          bool
}

func (f GetIndicatorFilter) ToJSONB() ([]byte, error) {
	return json.Marshal(f)
}

type SortOption struct {
	Customer string
	Supplier string
	ID       string
}

func (s SortOption) IsEmpty() bool {
	return s.Customer == "" && s.Supplier == "" && s.ID == ""
}
