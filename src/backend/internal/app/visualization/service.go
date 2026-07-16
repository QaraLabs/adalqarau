package visualization

import (
	"context"

	"github.com/QaraLabs/adalqarau/src/backend/internal/pb/visualization/v1/visualizationv1connect"
	homesvc "github.com/QaraLabs/adalqarau/src/backend/internal/service/home"
)

type riskIndicatorAccessService interface {
	AccessibleIndicators(ctx context.Context) (map[string]bool, error)
}

// Implementation provides the VisualizationService gRPC handlers.
// It reuses the home service which already has all visualization-related methods.
type Implementation struct {
	svc            *homesvc.Service
	riskIndicators riskIndicatorAccessService
}

// Ensure Implementation implements the Connect handler interface.
var _ visualizationv1connect.VisualizationServiceHandler = (*Implementation)(nil)

// NewVisualizationServiceServer creates a new visualization service implementation.
func NewVisualizationServiceServer(
	svc *homesvc.Service,
	riskIndicators riskIndicatorAccessService,
) *Implementation {
	return &Implementation{svc: svc, riskIndicators: riskIndicators}
}
