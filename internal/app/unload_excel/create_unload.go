package unload_excel

import (
	"context"

	"github.com/DACA-Project/daca-api/internal/api/shared"
	pb "github.com/DACA-Project/daca-api/internal/api/unload_excel"
	"github.com/DACA-Project/daca-api/internal/models"
	"github.com/DACA-Project/daca-api/internal/tools"

	"github.com/rs/zerolog/log"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (s *Implementation) CreateUnload(ctx context.Context, req *pb.CreateUnloadRequest) (*pb.CreateUnloadResponse, error) {
	if req.Author == "" {
		log.Error().Msg("Missing required field: Author")
		return nil, status.Errorf(codes.InvalidArgument, "Author must be provided")
	}

	contextInfo, err := tools.GetContextInfo(ctx)
	if err != nil {
		log.Error().Err(err).Msg("Failed to get context info")
		return nil, status.Errorf(codes.Internal, "Failed to get context info")
	}

	if req.Author != contextInfo.Username {
		log.Error().Msg("Author does not match the context info")
		return nil, status.Errorf(codes.PermissionDenied, "Author does not match the context info")
	}

	if req.Indicator == pb.Indicator_INDICATOR_UNKNOWN {
		log.Error().Msg("Invalid indicator provided")
		return nil, status.Errorf(codes.InvalidArgument, "Invalid indicator")
	}

	sortCriteria, err := tools.ExtractSortCriteria(req.Request.SortCriteria)
	if err != nil {
		log.Error().Err(err).Msg("Failed to extract sort criteria")
		return nil, status.Errorf(codes.InvalidArgument, "Invalid sorting parameters: %v", err)
	}

	searchText := models.SortOption{}
	if req.Request != nil && req.Request.SearchText != nil {
		searchText = models.SortOption{
			Customer: req.Request.SearchText.Customer,
			Supplier: req.Request.SearchText.Supplier,
			ID:       req.Request.SearchText.Id,
		}
	}

	filter, err := tools.RepackGetIndicatorFilter(
		req.Request.Page,
		req.Request.Limit,
		sortCriteria,
		searchText,
		contextInfo.Regions,
		req.Request.Year,
		shared.SortIndicator(req.Indicator),
		"",
	)
	if err != nil {
		log.Error().Err(err).Msg("Failed to repack request into filter")
		return nil, status.Errorf(codes.InvalidArgument, "Invalid request parameters: %v", err)
	}
	filter.IsFetchAll = req.Request.IsFetchAll

	unload := repackProtoToUnload(req, filter)

	unloadID, err := s.svc.CreateUnload(ctx, unload)
	if err != nil {
		log.Error().Err(err).Msg("Failed to create unload")
		return nil, status.Errorf(codes.Internal, "Could not create unload: %v", err)
	}

	return &pb.CreateUnloadResponse{
		UnloadId: unloadID,
	}, nil
}

func repackProtoToUnload(req *pb.CreateUnloadRequest, filter models.GetIndicatorFilter) models.Unload {
	return models.Unload{
		Priority:  int32(req.Priority),
		Status:    models.UnloadStatusCreated,
		Author:    req.Author,
		Indicator: models.Indicator(req.Indicator),
		Request:   filter,
	}
}
