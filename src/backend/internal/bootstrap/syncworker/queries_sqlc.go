package syncworker

import (
	unloadexcelbootstrap "github.com/QaraLabs/adalqarau/src/backend/internal/bootstrap/unloadexcel"
	contract "github.com/QaraLabs/adalqarau/src/backend/internal/service/contract"
	serviceconfig "github.com/QaraLabs/adalqarau/src/backend/internal/service/serviceconfig"
	syncpipeline "github.com/QaraLabs/adalqarau/src/backend/internal/service/syncpipeline"
)

type Queries interface {
	contract.Queries
	serviceconfig.Queries
	syncpipeline.Queries
	unloadexcelbootstrap.Queries
}
