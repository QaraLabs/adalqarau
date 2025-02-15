package models

import "encoding/json"

type GetIndicatorFilter struct {
	Page            int32
	Limit           int32
	Offset          int32
	SortCriteria    []string
	IsFetchAll      bool // Fetch all data if true, otherwise use pagination with Page, Offset, Limit and SortCriteria
	SearchText      string
	Regions         []int32
	Year            int32
	FaktTradeMethod string
}

func (f GetIndicatorFilter) ToJSONB() ([]byte, error) {
	return json.Marshal(f)
}
