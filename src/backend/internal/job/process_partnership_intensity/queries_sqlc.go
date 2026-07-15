package processpartnershipintensity

import (
	partnershipintensity "github.com/QaraLabs/adalqarau/src/backend/internal/service/partnership_intensity"
	serviceconfig "github.com/QaraLabs/adalqarau/src/backend/internal/service/serviceconfig"
)

type Queries interface {
	partnershipintensity.Queries
	serviceconfig.Queries
}
