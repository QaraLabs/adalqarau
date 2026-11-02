package admin

import (
	"context"
	"time"

	"connectrpc.com/connect"

	"github.com/QaraLabs/adalqarau/src/backend/internal/app/protomapping"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/apperror"
	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/admin/v1"
	unloadpb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/unload_excel/v1"
)

func (impl *Handler) GetUnloads(
	ctx context.Context,
	req *connect.Request[pb.GetUnloadsRequest],
) (*connect.Response[pb.GetUnloadsResponse], error) {
	filter := UnloadsFilter{
		Author: req.Msg.GetAuthor(),
	}
	if req.Msg.GetPagination() != nil {
		filter.Page = req.Msg.GetPagination().GetPage()
		filter.Limit = req.Msg.GetPagination().GetLimit()
	}

	result, err := impl.svc.GetUnloads(ctx, filter)
	if err != nil {
		return nil, apperror.Wrap(err, apperror.ReasonUnloadListFailed, apperror.Internal)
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
		Page:    protomapping.PageDescriptor(result.CurrentPage, result.CurrentLimit, result.TotalCount),
	}), nil
}
