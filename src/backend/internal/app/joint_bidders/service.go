package jointbidders

import (
	"github.com/QaraLabs/adalqarau/src/backend/internal/pb/joint_bidders/v1/joint_biddersv1connect"
	joint_bidders "github.com/QaraLabs/adalqarau/src/backend/internal/service/joint_bidders"
)

type Implementation struct {
	svc *joint_bidders.Service
}

// Ensure Implementation implements the Connect handler interface.
var _ joint_biddersv1connect.JointBiddersServiceHandler = (*Implementation)(nil)

func NewFrequentCobiddersServiceServer(svc *joint_bidders.Service) *Implementation {
	return &Implementation{svc: svc}
}
