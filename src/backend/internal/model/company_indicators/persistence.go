package companyindicators

import (
	"strconv"
	"strings"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/region"
)

// CompanySearchSort identifies the stable business ordering used for company search.
type CompanySearchSort int32

const (
	CompanySearchSortTotalIndicators CompanySearchSort = 1
	CompanySearchSortRiskScore       CompanySearchSort = 2
)

// SearchCompaniesRequest is the transport-neutral input for company search.
type SearchCompaniesRequest struct {
	Query              string
	IncludedIndicators []IndicatorType
	Sort               CompanySearchSort
	MinimumSignalCount int32
	Page               int32
	Limit              int32
}

// SearchCompaniesResult contains company search results and their total count.
type SearchCompaniesResult struct {
	Companies   []CompanyWithIndicatorCounts
	TotalCount  int32
	Page        int32
	Limit       int32
	TotalPages  int32
	LastUpdated *time.Time
}

// UserReport represents a company report belonging to a user.
type UserReport struct {
	ID              int64
	BIN             string
	ReportDate      time.Time
	RegionsScope    string
	IndicatorsScope string
	Bucket          string
	ObjectKey       string
	CreatedAt       time.Time
	ExpiresAt       *time.Time
}

// CanAccessRegions requires current access to cover the entire saved report scope.
func (r UserReport) CanAccessRegions(regions region.Regions) bool {
	_, allRegions := regions.AccessFilterInt32s()
	// Empty assignments were persisted as no_regions and mean unrestricted access.
	if r.RegionsScope == "no_regions" {
		return allRegions
	}
	for part := range strings.SplitSeq(r.RegionsScope, ",") {
		id, err := strconv.ParseInt(part, 10, 32)
		savedRegion := region.Region(id)
		if err != nil || !savedRegion.IsValid() || strconv.FormatInt(id, 10) != part {
			return false
		}
		if !allRegions && (savedRegion == region.Unspecified || !regions.HasRegion(savedRegion)) {
			return false
		}
	}
	return true
}

// IndicatorCounts is the public count breakdown shared by report listings.
type IndicatorCounts struct {
	ContractSumIncrease        int32
	PartnershipIntensity       int32
	AcceleratedPayments        int32
	SuperDumping               int32
	MinimalDumping             int32
	JointBidders               int32
	AnomalousPrices            int32
	ContractFragmentation      int32
	SeasonalYearEndSpike       int32
	DuplicatePlanCosts         int32
	UnitQuantityAnomalies      int32
	DirectAwardConcentration   int32
	RepeatedNeed               int32
	MultiSupplierFragmentation int32
	PaymentWithoutAct          int32
	SharedSupplierContacts     int32
	AnomalousPrepayment        int32
}

// UserReportResult is a transport-neutral report listing item.
type UserReportResult struct {
	ID              int64
	BIN             string
	ReportDate      time.Time
	IndicatorsScope string
	URL             string
	CreatedAt       time.Time
	CompanyName     string
	IndicatorCounts IndicatorCounts
}
