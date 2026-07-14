package processriskindicators

import (
	riskindicators "github.com/QaraLabs/adalqarau/src/backend/internal/service/risk_indicators"
	serviceconfig "github.com/QaraLabs/adalqarau/src/backend/internal/service/serviceconfig"
)

type Queries interface {
	riskindicators.Queries
	serviceconfig.Queries
}
