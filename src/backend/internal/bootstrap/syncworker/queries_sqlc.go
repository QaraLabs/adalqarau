package syncworker

import (
	unloadexcelbootstrap "github.com/QaraLabs/adalqarau/src/backend/internal/bootstrap/unloadexcel"
	contract "github.com/QaraLabs/adalqarau/src/backend/internal/repository/contract"
	serviceconfig "github.com/QaraLabs/adalqarau/src/backend/internal/repository/serviceconfig"
	syncpipeline "github.com/QaraLabs/adalqarau/src/backend/internal/repository/syncpipeline"
)

type Queries interface {
	contract.Queries
	serviceconfig.Queries
	syncpipeline.Queries
	unloadexcelbootstrap.Queries
}
