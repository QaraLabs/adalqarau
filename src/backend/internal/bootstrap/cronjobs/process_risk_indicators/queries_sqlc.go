package processriskindicators

import (
	riskindicators "github.com/QaraLabs/adalqarau/src/backend/internal/repository/risk_indicators"
	serviceconfig "github.com/QaraLabs/adalqarau/src/backend/internal/repository/serviceconfig"
)

type Queries interface {
	riskindicators.Queries
	serviceconfig.Queries
}
