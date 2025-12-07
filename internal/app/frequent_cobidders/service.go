package frequent_cobidders

import (
	pb "github.com/DACA-Project/daca-api/internal/pb/frequent_cobidders/v1"
	"github.com/DACA-Project/daca-api/internal/service/frequent_cobidders"
)

type Implementation struct {
	pb.UnimplementedFrequentCobiddersServiceServer
	svc *frequent_cobidders.Service
}

func NewFrequentCobiddersServiceServer(svc *frequent_cobidders.Service) *Implementation {
	return &Implementation{svc: svc}
}
