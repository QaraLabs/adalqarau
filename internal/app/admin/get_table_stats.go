package admin

import (
	"context"

	pb "github.com/DACA-Project/daca-api/internal/pb/admin/v1"
	"github.com/DACA-Project/daca-api/internal/tools/human_error"
)

func (i *Implementation) GetTableStats(
	ctx context.Context,
	_ *pb.GetTableStatsRequest,
) (*pb.GetTableStatsResponse, error) {
	const op = "GetTableStats"

	stats, err := i.svc.GetTableStats(ctx)
	if err != nil {
		return nil, human_error.GetHumanErrorOrWrap(
			op,
			err,
			"Не удалось получить статистику таблиц",
			human_error.Internal,
		)
	}

	tables := make([]*pb.TableStats, len(stats))
	for idx, s := range stats {
		tables[idx] = &pb.TableStats{
			Name:     s.Name,
			RowCount: s.RowCount,
		}
	}

	return &pb.GetTableStatsResponse{Tables: tables}, nil
}
