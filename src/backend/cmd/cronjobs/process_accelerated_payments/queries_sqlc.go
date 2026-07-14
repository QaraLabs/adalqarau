package processacceleratedpayments

import (
	acceleratedpayments "github.com/QaraLabs/adalqarau/src/backend/internal/service/accelerated_payments"
	serviceconfig "github.com/QaraLabs/adalqarau/src/backend/internal/service/serviceconfig"
)

type Queries interface {
	acceleratedpayments.Queries
	serviceconfig.Queries
}
