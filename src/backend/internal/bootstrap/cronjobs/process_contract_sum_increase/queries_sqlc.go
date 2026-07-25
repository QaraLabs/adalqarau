package processcontractsumincrease

import (
	contractsum "github.com/QaraLabs/adalqarau/src/backend/internal/repository/contract_sum_increase"
	serviceconfig "github.com/QaraLabs/adalqarau/src/backend/internal/repository/serviceconfig"
)

type Queries interface {
	contractsum.Queries
	serviceconfig.Queries
}
