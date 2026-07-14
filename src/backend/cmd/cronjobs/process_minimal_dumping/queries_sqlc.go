package processminimaldumping

import (
	minimaldumping "github.com/QaraLabs/adalqarau/src/backend/internal/service/minimal_dumping"
	serviceconfig "github.com/QaraLabs/adalqarau/src/backend/internal/service/serviceconfig"
)

type Queries interface {
	minimaldumping.Queries
	serviceconfig.Queries
}
