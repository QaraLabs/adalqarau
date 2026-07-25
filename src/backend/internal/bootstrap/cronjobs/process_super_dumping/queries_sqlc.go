package processsuperdumping

import (
	serviceconfig "github.com/QaraLabs/adalqarau/src/backend/internal/repository/serviceconfig"
	superdumping "github.com/QaraLabs/adalqarau/src/backend/internal/repository/super_dumping"
)

type Queries interface {
	serviceconfig.Queries
	superdumping.Queries
}
