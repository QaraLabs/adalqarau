package processanomalousprices

import (
	anomalousprices "github.com/QaraLabs/adalqarau/src/backend/internal/repository/anomalous_prices"
	serviceconfig "github.com/QaraLabs/adalqarau/src/backend/internal/repository/serviceconfig"
)

type Queries interface {
	anomalousprices.Queries
	serviceconfig.Queries
}
