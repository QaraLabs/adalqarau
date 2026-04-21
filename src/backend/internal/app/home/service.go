package home

import (
	"github.com/QaraLabs/adalqarau/src/backend/internal/pb/home/v1/homev1connect"
	"github.com/QaraLabs/adalqarau/src/backend/internal/service/home"
)

type Implementation struct {
	svc *home.Service
}

// Ensure Implementation implements the Connect handler interface.
var _ homev1connect.HomeServiceHandler = (*Implementation)(nil)

func NewHomeServiceServer(svc *home.Service) *Implementation {
	return &Implementation{svc: svc}
}
