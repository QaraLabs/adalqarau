package jointbidders

import (
	"github.com/QaraLabs/adalqarau/src/backend/internal/pb/indicators/v1/indicatorsv1connect"
	joint_bidders "github.com/QaraLabs/adalqarau/src/backend/internal/service/joint_bidders"
)

type Implementation struct {
	svc *joint_bidders.Service
}

// Ensure Implementation implements the Connect handler interface.
var _ indicatorsv1connect.JointBiddersServiceHandler = (*Implementation)(nil)

func NewFrequentCobiddersServiceServer(svc *joint_bidders.Service) *Implementation {
	return &Implementation{svc: svc}
}
