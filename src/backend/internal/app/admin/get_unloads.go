package admin

import (
	"context"
	"time"

	"connectrpc.com/connect"

	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/admin/v1"
	sharedpb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/shared/v1"
	unloadpb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/unload_excel/v1"
	"github.com/QaraLabs/adalqarau/src/backend/internal/service/admin"
	human_error "github.com/QaraLabs/adalqarau/src/backend/internal/tools/human_error"
)

func (impl *Implementation) GetUnloads(
	ctx context.Context,
	req *connect.Request[pb.GetUnloadsRequest],
) (*connect.Response[pb.GetUnloadsResponse], error) {
	const op = "admin.Implementation.GetUnloads"

	filter := admin.UnloadsFilter{
		Author: req.Msg.GetAuthor(),
	}
	if req.Msg.GetPagination() != nil {
		filter.Page = req.Msg.GetPagination().GetPage()
		filter.Limit = req.Msg.GetPagination().GetLimit()
	}

	result, err := impl.svc.GetUnloads(ctx, filter)
	if err != nil {
		return nil, human_error.GetHumanErrorOrWrap(
			op,
			err,
			"Не удалось получить список выгрузок",
			human_error.Internal,
		)
	}

	unloads := make([]*pb.AdminUnload, len(result.Unloads))
	for idx, unload := range result.Unloads {
		unloads[idx] = &pb.AdminUnload{
			Id:                                unload.ID,
			Author:                            unload.Author,
			Status:                            unloadpb.UnloadStatus(unload.Status),
			Indicator:                         unloadpb.Indicator(unload.Indicator),
			Url:                               unload.URL,
			CreatedAt:                         unload.CreatedAt.Format("2006-01-02 15:04:05"),
			UpdatedAt:                         unload.UpdatedAt.Format("2006-01-02 15:04:05"),
			PublicationReconciliationFailed:   unload.PublicationReconciliationFailed,
			PublicationObjectId:               unload.PublicationObjectID,
			PublicationReconciliationAttempts: unload.PublicationAttempts,
		}
		if unload.PublicationNextRetryAt != nil {
			unloads[idx].PublicationReconciliationNextRetryAt = unload.PublicationNextRetryAt.UTC().Format(time.RFC3339)
		}
	}

	return connect.NewResponse(&pb.GetUnloadsResponse{
		Unloads: unloads,
		Page: &sharedpb.PageDescriptor{
			CurrentPage:  result.CurrentPage,
			TotalPages:   result.TotalPages,
			TotalCount:   int32(result.TotalCount),
			CurrentLimit: result.CurrentLimit,
		},
	}), nil
}
