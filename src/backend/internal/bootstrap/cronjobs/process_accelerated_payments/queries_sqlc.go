package processacceleratedpayments

import (
	acceleratedpayments "github.com/QaraLabs/adalqarau/src/backend/internal/repository/accelerated_payments"
	serviceconfig "github.com/QaraLabs/adalqarau/src/backend/internal/repository/serviceconfig"
)

type Queries interface {
	acceleratedpayments.Queries
	serviceconfig.Queries
}
