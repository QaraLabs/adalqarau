package home

import (
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/region"
)

type IndicatorStatusCounts struct{ Pending, InProgress, Resolved, Rejected int64 }
type IndicatorSummary struct {
	Indicator, Label, Route string
	Counts                  IndicatorStatusCounts
	LastUpdated             *time.Time
}
type MyTask struct {
	Indicator              string
	EntityID               int64
	Description, MainValue string
	AssignedAt             time.Time
	RegionID               int32
}
type ActivityItem struct {
	ID                                int64
	Timestamp                         time.Time
	Action, Indicator, IndicatorLabel string
	EntityID                          int64
	Comment                           *string
	Username                          string
	RegionID                          int32
}
type DecisionItem struct {
	Indicator, IndicatorLabel string
	EntityID                  int64
	Status, ResolvedBy        string
	ResolvedAt                time.Time
	Comment                   *string
	RegionID                  int32
}
type IndicatorYearData struct {
	Indicator, Label string
	Years            []YearCount
}
type YearCount struct {
	Year  int32
	Count int64
}
type RegionIndicatorData struct {
	RegionID                                                                                  int32
	RegionName                                                                                string
	Indicators                                                                                []IndicatorCount
	TotalContracts, Contracts10MCount, DirectContractsCount, Items100KCount, UniquePairsCount int64
}
type IndicatorCount struct {
	Indicator, Label string
	Count            int64
}
type MarketYearStats struct {
	Year                                                                                                                       int32
	ContractCount, UniqueSuppliers, UniqueCustomers, Contracts10MCount, DirectContractsCount, Items100KCount, UniquePairsCount int64
}
type MarketStatsResult struct {
	Years                                          []MarketYearStats
	TotalContracts, TotalCustomers, TotalSuppliers int64
}
type TenderCompetitionYearStats struct {
	Year            int32
	AvgParticipants float64
	TotalTenders    int64
}
type ParticipantCountBucket struct {
	ParticipantCount int32
	TenderCount      int64
	Label            string
}
type TenderParticipantDistributionResult struct {
	Buckets      []ParticipantCountBucket
	TotalTenders int64
}
type HighRiskCobiddersYearStats struct {
	Year      int32
	PairCount int64
}
type TradeMethodPartnershipData struct {
	TradeMethod, TradeMethodKk string
	Years                      []PartnershipYearData
}
type PartnershipYearData struct {
	Year  int32
	Count int64
}
type PartnershipByTradeMethodResult struct {
	TradeMethods          []TradeMethodPartnershipData
	AvailableTradeMethods []string
}
type RegionalTrendsResult struct {
	RegionID                                                                                           int32
	RegionName                                                                                         string
	Indicators                                                                                         []IndicatorYearData
	ContractsByYear, Contracts10MByYears, DirectContractsByYears, Items100KByYears, UniquePairsByYears []YearCount
}
type CompanyGraphEdge struct {
	SourceBIN, TargetBIN                                  string
	Count                                                 int64
	CustomerPercentage, SupplierPercentage, MaxPercentage float64
	RegionID, Status                                      int32
	IndicatorID                                           int64
}
type CompanyGraphFilter struct {
	Year          *int32
	Regions       region.Regions
	MinEdgeWeight int32
	MinPercentage float64
	MaxEdges      int32
	FocusBIN      string
}
