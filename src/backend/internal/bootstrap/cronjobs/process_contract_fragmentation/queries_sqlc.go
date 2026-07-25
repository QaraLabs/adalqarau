package processcontractfragmentation

import (
	contractfragmentation "github.com/QaraLabs/adalqarau/src/backend/internal/repository/contract_fragmentation"
	serviceconfig "github.com/QaraLabs/adalqarau/src/backend/internal/repository/serviceconfig"
)

type Queries interface {
	contractfragmentation.Queries
	serviceconfig.Queries
}
