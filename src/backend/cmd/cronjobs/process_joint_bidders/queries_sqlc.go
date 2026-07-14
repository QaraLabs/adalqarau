package processjointbidders

import (
	jointbidders "github.com/QaraLabs/adalqarau/src/backend/internal/service/joint_bidders"
	serviceconfig "github.com/QaraLabs/adalqarau/src/backend/internal/service/serviceconfig"
)

type Queries interface {
	jointbidders.Queries
	serviceconfig.Queries
}
