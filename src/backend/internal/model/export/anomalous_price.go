package export

import "github.com/QaraLabs/adalqarau/src/backend/internal/model/company"

// AnomalousPrice is the transport-neutral row shared by anomalous-price
// producers and export renderers.
type AnomalousPrice struct {
	ID               int64
	ContractID       int64
	ContractPlanID   int64
	RefEnstruCode    string
	RefEnstruName    *string
	RefUnitsCode     string
	ActualPrice      float64
	ComparedPrice    *float64
	ComparedUnitCode string
	ComparedTo       *string
	// The portal's reference price, shown beside the comparison. The deviation
	// is negative when the compared price is lower.
	EnstruMedianPrice  *float64
	EnstruDeviationPct *float64
	// The group the item was compared with, and the boundary that decided.
	GoszakupMedianPrice   *float64
	GoszakupDeviationPct  *float64
	GoszakupLowerQuartile *float64
	GoszakupUpperQuartile *float64
	GoszakupBoundaryPrice *float64
	GoszakupGroupSize     *int64
	CustomerBin           string
	SupplierBin           string
	Customer              *company.Company
	Supplier              *company.Company
	RegionID              int
	Year                  int
}

// AnomalousPriceCriteria describes filtering, pagination, and sorting for an
// anomalous-price export source.
type AnomalousPriceCriteria struct {
	Page  int
	Limit int
	// Offset is where an export read starts; pages do not apply to one.
	Offset         int
	Year           *int
	Years          []int32
	Months         []int32
	TradeMethods   []string
	CustomerSearch string
	CustomerBIN    string
	SupplierSearch string
	SupplierBIN    string
	IDSearch       string
	ContractID     string
	DeviationType  *int
	SortField      *string
	SortOrder      *string
	TruCode        *string
	Regions        []int
	MinDeviation   *float64
	MaxDeviation   *float64
}
