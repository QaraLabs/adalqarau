package minimal_dumping

import (
	"github.com/QaraLabs/adalqarau/src/backend/internal/pb/minimal_dumping/v1/minimal_dumpingv1connect"
	minimaldumping "github.com/QaraLabs/adalqarau/src/backend/internal/service/minimal_dumping"
)

type Implementation struct {
	svc *minimaldumping.Service
}

// Ensure Implementation implements the Connect handler interface.
var _ minimal_dumpingv1connect.MinimalDumpingServiceHandler = (*Implementation)(nil)

func NewMinimalDumpingContractServiceServer(svc *minimaldumping.Service) *Implementation {
	return &Implementation{svc: svc}
}
