package anomalousprices

import "github.com/QaraLabs/adalqarau/src/backend/internal/model/company"

type AnomalousPrice struct {
	ID                   int64
	ContractID           int64
	ContractPlanID       int64
	RefEnstruCode        string
	RefEnstruName        *string
	RefUnitsCode         string
	ActualPrice          float64
	ComparedPrice        *float64
	ComparedUnitCode     string
	ComparedToSource     *string
	ComparedTo           *string
	EnstruMedianPrice    *float64
	EnstruDeviationPct   *float64
	GoszakupMedianPrice  *float64
	GoszakupDeviationPct *float64
	CustomerBin          string
	SupplierBin          string
	Customer             *company.Company
	Supplier             *company.Company
	RegionID             int
	Year                 int
}

type PriceContract struct {
	ContractID       int64
	ContractPlanID   int64
	CustomerBin      string
	SupplierBin      string
	RefEnstruCode    string
	RefUnitsCode     string
	RefEnstruName    *string
	Price            float64
	ComparedPrice    *float64
	ComparedTo       *string
	ComparedUnitCode *string
	Year             int
}

type PriceComparison struct {
	Actual              PriceContract
	Median              *PriceContract
	ComparedToSource    string
	MedianPrice         float64
	DeviationPercentage float64
	ComparedTo          *string
}

type GetParams struct {
	Page                      int
	Limit                     int
	Year                      *int
	Years                     []int32
	Months                    []int32
	TradeMethods              []string
	CustomerSearch            string
	CustomerBIN               string
	SupplierSearch            string
	SupplierBIN               string
	IDSearch                  string
	ContractID                string
	DeviationType             *int
	SortField                 *string
	SortOrder                 *string
	TruCode                   *string
	Regions                   []int
	ExtremeDeviationThreshold *float64
	MinDeviation              *float64
	MaxDeviation              *float64
}
