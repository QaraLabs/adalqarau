package processjointbidders

import (
	jointbidders "github.com/QaraLabs/adalqarau/src/backend/internal/repository/joint_bidders"
	serviceconfig "github.com/QaraLabs/adalqarau/src/backend/internal/repository/serviceconfig"
)

type Queries interface {
	jointbidders.Queries
	serviceconfig.Queries
}
