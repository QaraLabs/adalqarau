package processcontractfragmentation

import (
	contractfragmentation "github.com/QaraLabs/adalqarau/src/backend/internal/service/contract_fragmentation"
	serviceconfig "github.com/QaraLabs/adalqarau/src/backend/internal/service/serviceconfig"
)

type Queries interface {
	contractfragmentation.Queries
	serviceconfig.Queries
}
