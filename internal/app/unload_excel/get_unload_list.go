package unload_excel

import (
	"context"

	"github.com/DACA-Project/daca-api/internal/models"
	shared "github.com/DACA-Project/daca-api/internal/pb/shared/v1"
	pb "github.com/DACA-Project/daca-api/internal/pb/unload_excel/v1"

	"github.com/rs/zerolog/log"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"
)

func (i *Implementation) GetUnloadList(
	ctx context.Context,
	req *pb.GetUnloadListRequest,
) (*pb.GetUnloadListResponse, error) {
	if req.GetLogin() == "" {
		log.Error().Msg("Missing login in GetUnloadListRequest")
		return nil, status.Errorf(codes.InvalidArgument, "Login must be provided")
	}

	unloads, err := i.svc.GetUnloadListByLogin(ctx, req.GetLogin())
	if err != nil {
		log.Error().Err(err).Msg("Failed to retrieve unload list")
		return nil, status.Errorf(codes.Internal, "Could not fetch unload list: %v", err)
	}

	var unloadInfos []*pb.UnloadInfo
	for _, unload := range unloads {
		unloadInfos = append(unloadInfos, mapUnloadToProto(unload))
	}

	return &pb.GetUnloadListResponse{
		Unloads: unloadInfos,
	}, nil
}

func mapUnloadToProto(unload models.Unload) *pb.UnloadInfo {
	return &pb.UnloadInfo{
		UnloadId:  unload.ID,
		Author:    unload.Author,
		Priority:  pb.Priority(unload.Priority),
		Request:   mapRequestToProto(unload.Request),
		Status:    pb.UnloadStatus(unload.Status),
		CreatedAt: timestamppb.New(unload.CreatedAt),
		UpdatedAt: timestamppb.New(unload.UpdatedAt),
		Indicator: pb.Indicator(unload.Indicator),
	}
}

func mapRequestToProto(req models.GetIndicatorFilter) *pb.Request {
	return &pb.Request{
		Page:       req.Page,
		Limit:      req.Limit,
		IsFetchAll: req.IsFetchAll,
		SearchText: &shared.SortOptions{
			Customer: req.SearchText.Customer,
			Supplier: req.SearchText.Supplier,
			Id:       req.SearchText.ID,
		},
	}
}
