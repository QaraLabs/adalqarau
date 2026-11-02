package jointbidders

import (
	"github.com/QaraLabs/adalqarau/src/backend/internal/pb/indicators/v1/indicatorsv1connect"
	"github.com/QaraLabs/adalqarau/src/backend/internal/service/indicator"
)

type Implementation struct {
	svc *indicator.JointBidders
}

// Ensure Implementation implements the Connect handler interface.
var _ indicatorsv1connect.JointBiddersServiceHandler = (*Implementation)(nil)

func NewFrequentCobiddersServiceServer(svc *indicator.JointBidders) *Implementation {
	return &Implementation{svc: svc}
}
