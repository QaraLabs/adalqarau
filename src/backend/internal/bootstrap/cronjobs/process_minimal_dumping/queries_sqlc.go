package processminimaldumping

import (
	minimaldumping "github.com/QaraLabs/adalqarau/src/backend/internal/repository/minimal_dumping"
	serviceconfig "github.com/QaraLabs/adalqarau/src/backend/internal/repository/serviceconfig"
)

type Queries interface {
	minimaldumping.Queries
	serviceconfig.Queries
}
