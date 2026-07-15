package syncworker

import (
	contract "github.com/QaraLabs/adalqarau/src/backend/internal/service/contract"
	serviceconfig "github.com/QaraLabs/adalqarau/src/backend/internal/service/serviceconfig"
	syncpipeline "github.com/QaraLabs/adalqarau/src/backend/internal/service/syncpipeline"
	unloadwiring "github.com/QaraLabs/adalqarau/src/backend/internal/service/unload_excel/wiring"
)

type Queries interface {
	contract.Queries
	serviceconfig.Queries
	syncpipeline.Queries
	unloadwiring.Queries
}
