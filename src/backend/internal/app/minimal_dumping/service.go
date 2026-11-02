package minimaldumping

import (
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/analysis"
	"github.com/QaraLabs/adalqarau/src/backend/internal/pb/indicators/v1/indicatorsv1connect"
	"github.com/QaraLabs/adalqarau/src/backend/internal/service/indicator"
)

type Implementation struct {
	svc *indicator.Service[analysis.MinimalDumpingContract]
}

// Ensure Implementation implements the Connect handler interface.
var _ indicatorsv1connect.MinimalDumpingServiceHandler = (*Implementation)(nil)

func NewMinimalDumpingContractServiceServer(svc *indicator.Service[analysis.MinimalDumpingContract]) *Implementation {
	return &Implementation{svc: svc}
}
