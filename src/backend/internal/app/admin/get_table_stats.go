package admin

import (
	"context"

	"connectrpc.com/connect"

	pb "github.com/DACA-Project/daca/src/backend/internal/pb/admin/v1"
	"github.com/DACA-Project/daca/src/backend/internal/tools/human_error"
)

func (i *Implementation) GetTableStats(
	ctx context.Context,
	_ *connect.Request[pb.GetTableStatsRequest],
) (*connect.Response[pb.GetTableStatsResponse], error) {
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

	return connect.NewResponse(&pb.GetTableStatsResponse{Tables: tables}), nil
}
