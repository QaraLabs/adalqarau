package minimaldumping

import (
	"github.com/QaraLabs/adalqarau/src/backend/internal/pb/indicators/v1/indicatorsv1connect"
	minimaldumping "github.com/QaraLabs/adalqarau/src/backend/internal/service/minimal_dumping"
)

type Implementation struct {
	svc *minimaldumping.Service
}

// Ensure Implementation implements the Connect handler interface.
var _ indicatorsv1connect.MinimalDumpingServiceHandler = (*Implementation)(nil)

func NewMinimalDumpingContractServiceServer(svc *minimaldumping.Service) *Implementation {
	return &Implementation{svc: svc}
}
