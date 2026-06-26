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
	Status               int
	Reason               *string
	AssignedTo           *string
	AssignedToName       *string
}

type GetParams struct {
	Page          int
	Limit         int
	Year          *int
	Search        *string
	SearchVariant *string
	DeviationType *int
	SortField     *string
	SortOrder     *string
	Status        *int
	TruCode       *string
	Regions       []int
}
