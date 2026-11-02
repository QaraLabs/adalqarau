package activetenders

import (
	"context"
	"time"

	"connectrpc.com/connect"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/apperror"
	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/active_tenders/v1"
	"github.com/QaraLabs/adalqarau/src/backend/internal/pb/active_tenders/v1/active_tendersv1connect"
	sharedv1 "github.com/QaraLabs/adalqarau/src/backend/internal/pb/shared/v1"
	service "github.com/QaraLabs/adalqarau/src/backend/internal/service/active_tenders"
	context_info "github.com/QaraLabs/adalqarau/src/backend/internal/tools/context_info"
)

type Implementation struct {
	active_tendersv1connect.UnimplementedActiveTendersServiceHandler
	service *service.Service
}

func New(service *service.Service) *Implementation { return &Implementation{service: service} }

func (i *Implementation) ListActiveTenders(
	ctx context.Context,
	req *connect.Request[pb.ListActiveTendersRequest],
) (*connect.Response[pb.ListActiveTendersResponse], error) {
	info, err := context_info.GetContextInfo(ctx)
	if err != nil {
		return nil, apperror.Unauthorized(err, apperror.ReasonUserNotAuthenticated)
	}
	rows, next, err := i.service.List(ctx, info.Regions, req.Msg.GetAfterId(), req.Msg.GetPageSize())
	if err != nil {
		return nil, err
	}
	response := &pb.ListActiveTendersResponse{Tenders: make([]*pb.ActiveTender, 0, len(rows)), NextAfterId: next}
	for _, row := range rows {
		tender := &pb.ActiveTender{
			Id: row.ID, Number: row.Number, NameRu: row.NameRu, NameKk: row.NameKk,
			CustomerBin: row.CustomerBin, CustomerNameRu: row.CustomerNameRu,
			CustomerNameKk: row.CustomerNameKk, PublishedAt: formatTimestamp(row.PublishedAt),
			ApplicationDeadline: formatTimestamp(row.Deadline), StatusId: row.StatusID,
			StatusRu: row.StatusRu, StatusKk: row.StatusKk, TotalSum: row.TotalSum,
			CustomerRegion: sharedv1.Region(row.CustomerRegion),
			Items:          make([]*pb.ActiveTenderItem, 0, len(row.Items)),
		}
		for _, item := range row.Items {
			var lotID *int64
			if item.LotID != 0 {
				lotID = &item.LotID
			}
			tender.Items = append(tender.Items, &pb.ActiveTenderItem{
				Id: item.ID, NameRu: item.NameRu, NameKk: item.NameKk,
				LotId:      lotID,
				EnstruCode: item.EnstruCode, UnitCode: item.UnitCode,
				Quantity: item.Quantity, Amount: item.Amount,
				HistoricalAveragePrice: item.HistoricalAveragePrice,
			})
		}
		response.Tenders = append(response.Tenders, tender)
	}
	return connect.NewResponse(response), nil
}

func formatTimestamp(value time.Time) string { return value.Format(time.RFC3339) }
