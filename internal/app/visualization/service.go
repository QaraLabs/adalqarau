package visualization

import (
	pb "github.com/DACA-Project/daca-api/internal/pb/visualization/v1"
	homesvc "github.com/DACA-Project/daca-api/internal/service/home"
)

// Implementation provides the VisualizationService gRPC handlers.
// It reuses the home service which already has all visualization-related methods.
type Implementation struct {
	pb.UnimplementedVisualizationServiceServer
	svc *homesvc.Service
}

// NewVisualizationServiceServer creates a new visualization service implementation.
func NewVisualizationServiceServer(svc *homesvc.Service) *Implementation {
	return &Implementation{svc: svc}
}
