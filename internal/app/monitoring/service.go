package monitoring

import (
	"context"

	pb "github.com/DACA-Project/daca-api/internal/api/monitoring"
	"github.com/DACA-Project/daca-api/internal/models"
)

type Service interface {
	GetMonitoringInfo(ctx context.Context) (models.MonitoringInfo, error)
}

type Implementation struct {
	pb.UnimplementedMonitoringServiceServer
	svc Service
}

func NewMonitoringServiceServer(svc Service) *Implementation {
	return &Implementation{svc: svc}
}
