package company_indicators

import (
	"strings"

	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/company_indicators/v1"
)

func riskLevelToProto(level string) pb.RiskLevel {
	switch strings.ToLower(level) {
	case "high":
		return pb.RiskLevel_RISK_LEVEL_HIGH
	case "medium":
		return pb.RiskLevel_RISK_LEVEL_MEDIUM
	case "low":
		return pb.RiskLevel_RISK_LEVEL_LOW
	default:
		return pb.RiskLevel_RISK_LEVEL_UNSPECIFIED
	}
}
