package visualization

import (
	"github.com/QaraLabs/adalqarau/src/backend/internal/pb/visualization/v1/visualizationv1connect"
	homesvc "github.com/QaraLabs/adalqarau/src/backend/internal/service/home"
	riskindicatorssvc "github.com/QaraLabs/adalqarau/src/backend/internal/service/risk_indicators"
)

// Implementation provides the VisualizationService gRPC handlers.
// It reuses the home service which already has all visualization-related methods.
type Implementation struct {
	svc            *homesvc.Service
	riskIndicators *riskindicatorssvc.Service
}

// Ensure Implementation implements the Connect handler interface.
var _ visualizationv1connect.VisualizationServiceHandler = (*Implementation)(nil)

// NewVisualizationServiceServer creates a new visualization service implementation.
func NewVisualizationServiceServer(
	svc *homesvc.Service,
	riskIndicators *riskindicatorssvc.Service,
) *Implementation {
	return &Implementation{svc: svc, riskIndicators: riskIndicators}
}
