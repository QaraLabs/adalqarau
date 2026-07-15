package processsuperdumping

import (
	serviceconfig "github.com/QaraLabs/adalqarau/src/backend/internal/service/serviceconfig"
	superdumping "github.com/QaraLabs/adalqarau/src/backend/internal/service/super_dumping"
)

type Queries interface {
	serviceconfig.Queries
	superdumping.Queries
}
