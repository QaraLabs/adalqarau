package processpartnershipintensity

import (
	partnershipintensity "github.com/QaraLabs/adalqarau/src/backend/internal/repository/partnership_intensity"
	serviceconfig "github.com/QaraLabs/adalqarau/src/backend/internal/repository/serviceconfig"
)

type Queries interface {
	partnershipintensity.Queries
	serviceconfig.Queries
}
