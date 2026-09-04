package suspiciouscontracts

import (
	"context"
	"time"

	model "github.com/QaraLabs/adalqarau/src/backend/internal/model/suspicious_contracts"
	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/suspicious_contracts/v1"
)

type service interface {
	GetExecutionDetails(context.Context, int64, []int64) (model.ExecutionDetails, error)
	GetIndicatorWeights(context.Context) ([]model.IndicatorWeightInfo, error)
	GetScoreHistory(
		context.Context,
		int64,
		*time.Time,
		*time.Time,
		int,
		[]int64,
	) ([]model.ScoreHistoryPoint, error)
	ListContracts(context.Context, model.ListFilter) ([]model.Contract, int64, *time.Time, bool, error)
	ListFilterOptions(context.Context) ([]int32, []string, error)
}

type Implementation struct {
	pb.UnimplementedSuspiciousContractsServiceServer
	svc service
}

func NewSuspiciousContractsServiceServer(svc service) *Implementation {
	return &Implementation{svc: svc}
}
