package processcontractsumincrease

import (
	contractsum "github.com/QaraLabs/adalqarau/src/backend/internal/service/contract_sum_increase"
	serviceconfig "github.com/QaraLabs/adalqarau/src/backend/internal/service/serviceconfig"
)

type Queries interface {
	contractsum.Queries
	serviceconfig.Queries
}
