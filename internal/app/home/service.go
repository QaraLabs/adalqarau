package home

import (
	pb "github.com/DACA-Project/daca-api/internal/pb/home/v1"
	"github.com/DACA-Project/daca-api/internal/service/home"
)

type Implementation struct {
	pb.UnimplementedHomeServiceServer
	svc *home.Service
}

func NewHomeServiceServer(svc *home.Service) *Implementation {
	return &Implementation{svc: svc}
}
