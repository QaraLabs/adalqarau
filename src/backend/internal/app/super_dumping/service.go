package superdumping

import (
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/analysis"
	"github.com/QaraLabs/adalqarau/src/backend/internal/pb/indicators/v1/indicatorsv1connect"
	"github.com/QaraLabs/adalqarau/src/backend/internal/service/indicator"
)

type Implementation struct {
	svc *indicator.Service[analysis.DumpingContract]
}

// Ensure Implementation implements the Connect handler interface.
var _ indicatorsv1connect.SuperDumpingServiceHandler = (*Implementation)(nil)

func NewDumpingContractServiceServer(svc *indicator.Service[analysis.DumpingContract]) *Implementation {
	return &Implementation{svc: svc}
}
