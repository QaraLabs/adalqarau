package superdumping

import (
	"github.com/QaraLabs/adalqarau/src/backend/internal/pb/indicators/v1/indicatorsv1connect"
	dumping "github.com/QaraLabs/adalqarau/src/backend/internal/service/super_dumping"
)

type Implementation struct {
	svc *dumping.Service
}

// Ensure Implementation implements the Connect handler interface.
var _ indicatorsv1connect.SuperDumpingServiceHandler = (*Implementation)(nil)

func NewDumpingContractServiceServer(svc *dumping.Service) *Implementation {
	return &Implementation{svc: svc}
}
