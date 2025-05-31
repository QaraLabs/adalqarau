package unload_excel

import (
	"context"

	"github.com/DACA-Project/daca-api/internal/models"
	shared "github.com/DACA-Project/daca-api/internal/pb/shared/v1"
	pb "github.com/DACA-Project/daca-api/internal/pb/unload_excel/v1"
	"github.com/DACA-Project/daca-api/internal/tools"

	"github.com/rs/zerolog/log"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (i *Implementation) CreateUnload(
	ctx context.Context,
	req *pb.CreateUnloadRequest,
) (*pb.CreateUnloadResponse, error) {
	if req.GetAuthor() == "" {
		log.Error().Msg("Missing required field: Author")
		return nil, status.Errorf(codes.InvalidArgument, "Author must be provided")
	}

	contextInfo, err := tools.GetContextInfo(ctx)
	if err != nil {
		log.Error().Err(err).Msg("Failed to get context info")
		return nil, status.Errorf(codes.Internal, "Failed to get context info")
	}

	if req.GetAuthor() != contextInfo.Username {
		log.Error().Msg("Author does not match the context info")
		return nil, status.Errorf(codes.PermissionDenied, "Author does not match the context info")
	}

	if req.GetIndicator() == pb.Indicator_INDICATOR_UNSPECIFIED {
		log.Error().Msg("Invalid indicator provided")
		return nil, status.Errorf(codes.InvalidArgument, "Invalid indicator")
	}

	sortCriteria, err := tools.ExtractSortCriteria(req.GetRequest().GetSortCriteria())
	if err != nil {
		log.Error().Err(err).Msg("Failed to extract sort criteria")
		return nil, status.Errorf(codes.InvalidArgument, "Invalid sorting parameters: %v", err)
	}

	searchText := models.SortOption{}
	if req.GetRequest() != nil && req.GetRequest().GetSearchText() != nil {
		searchText = models.SortOption{
			Customer: req.GetRequest().GetSearchText().GetCustomer(),
			Supplier: req.GetRequest().GetSearchText().GetSupplier(),
			ID:       req.GetRequest().GetSearchText().GetId(),
		}
	}

	filter, err := tools.RepackGetIndicatorFilter(
		req.GetRequest().GetPage(),
		req.GetRequest().GetLimit(),
		sortCriteria,
		searchText,
		contextInfo.Regions,
		req.GetRequest().GetYear(),
		shared.SortIndicator(req.GetIndicator()),
		"",
	)
	if err != nil {
		log.Error().Err(err).Msg("Failed to repack request into filter")
		return nil, status.Errorf(codes.InvalidArgument, "Invalid request parameters: %v", err)
	}
	filter.IsFetchAll = req.GetRequest().GetIsFetchAll()

	unload := repackProtoToUnload(req, filter)

	unloadID, err := i.svc.CreateUnload(ctx, unload)
	if err != nil {
		log.Error().Err(err).Msg("Failed to create unload")
		return nil, status.Errorf(codes.Internal, "Could not create unload: %v", err)
	}

	return &pb.CreateUnloadResponse{
		UnloadId: unloadID,
	}, nil
}

func repackProtoToUnload(
	req *pb.CreateUnloadRequest,
	filter models.GetIndicatorFilter,
) models.Unload {
	return models.Unload{
		Priority:  int32(req.GetPriority()),
		Status:    models.UnloadStatusCreated,
		Author:    req.GetAuthor(),
		Indicator: models.Indicator(req.GetIndicator()),
		Request:   filter,
	}
}
