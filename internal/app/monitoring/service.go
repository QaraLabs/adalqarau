package monitoring

import (
	"context"

	"github.com/DACA-Project/daca-api/internal/models"
	pb "github.com/DACA-Project/daca-api/internal/pb/monitoring"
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
