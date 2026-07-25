package companyindicators

import "time"

// SearchCompaniesResult contains company search results and their total count.
type SearchCompaniesResult struct {
	Companies  []CompanyWithIndicatorCounts
	TotalCount int32
}

// UserReport represents a company report belonging to a user.
type UserReport struct {
	ID              int64
	BIN             string
	ReportDate      time.Time
	IndicatorsScope string
	Bucket          string
	ObjectKey       string
	CreatedAt       time.Time
}
