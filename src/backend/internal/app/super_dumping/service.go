package super_dumping

import (
	"github.com/DACA-Project/daca-api/internal/pb/super_dumping/v1/super_dumpingv1connect"
	dumping "github.com/DACA-Project/daca-api/internal/service/super_dumping"
)

type Implementation struct {
	svc *dumping.Service
}

// Ensure Implementation implements the Connect handler interface.
var _ super_dumpingv1connect.SuperDumpingServiceHandler = (*Implementation)(nil)

func NewDumpingContractServiceServer(svc *dumping.Service) *Implementation {
	return &Implementation{svc: svc}
}
