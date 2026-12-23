package anomalousprices

import exportmodel "github.com/QaraLabs/adalqarau/src/backend/internal/model/export"

// AnomalousPrice is kept as an alias for existing application consumers.
// Shared producer/export boundaries use export.AnomalousPrice directly.
type AnomalousPrice = exportmodel.AnomalousPrice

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
	// SignedVersion tells that the item is no longer in force: the contract
	// was amended or ended after it was signed for the item.
	SignedVersion bool
}

type PriceComparison struct {
	Actual              PriceContract
	Median              *PriceContract
	MedianPrice         float64
	DeviationPercentage float64
	LowerQuartile       *float64
	UpperQuartile       *float64
	BoundaryPrice       *float64
	GroupSize           *int64
	ComparedTo          *string
}

// GetParams is kept as an alias for existing application consumers.
// Shared producer/export boundaries use export.AnomalousPriceCriteria directly.
type GetParams = exportmodel.AnomalousPriceCriteria
