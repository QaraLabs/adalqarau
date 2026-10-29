package companyindicators

// Review bands of a company's risk score.
const (
	RiskLevelHigh   = "high"
	RiskLevelMedium = "medium"
	RiskLevelLow    = "low"

	// CompanyRiskHighThreshold and CompanyRiskMediumThreshold are the lowest
	// scores of the high and medium bands.
	CompanyRiskHighThreshold   = int32(66)
	CompanyRiskMediumThreshold = int32(31)
)

// CompanyRiskLevel returns the review band of a company's risk score. The
// score prioritises review; it is not a finding.
func CompanyRiskLevel(score int32) string {
	switch {
	case score >= CompanyRiskHighThreshold:
		return RiskLevelHigh
	case score >= CompanyRiskMediumThreshold:
		return RiskLevelMedium
	default:
		return RiskLevelLow
	}
}
