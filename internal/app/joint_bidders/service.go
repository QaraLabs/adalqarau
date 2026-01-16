package joint_bidders

import (
	pb "github.com/DACA-Project/daca-api/internal/pb/joint_bidders/v1"
	"github.com/DACA-Project/daca-api/internal/service/joint_bidders"
)

type Implementation struct {
	pb.UnimplementedJointBiddersServiceServer
	svc *joint_bidders.Service
}

func NewFrequentCobiddersServiceServer(svc *joint_bidders.Service) *Implementation {
	return &Implementation{svc: svc}
}
