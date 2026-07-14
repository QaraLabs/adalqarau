package processanalytics

import (
	analytics "github.com/QaraLabs/adalqarau/src/backend/internal/service/analytics"
	serviceconfig "github.com/QaraLabs/adalqarau/src/backend/internal/service/serviceconfig"
)

type Queries interface {
	analytics.Queries
	serviceconfig.Queries
}
