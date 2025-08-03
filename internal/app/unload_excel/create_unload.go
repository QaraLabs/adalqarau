package unload_excel

import (
	"context"

	"github.com/DACA-Project/daca-api/internal/tools/logger"

	"github.com/DACA-Project/daca-api/internal/model/export"

	shared "github.com/DACA-Project/daca-api/internal/pb/shared/v1"
	pb "github.com/DACA-Project/daca-api/internal/pb/unload_excel/v1"
	"github.com/DACA-Project/daca-api/internal/tools/contextinfo"
	"github.com/DACA-Project/daca-api/internal/tools/filters"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (i *Implementation) CreateUnload(
	ctx context.Context,
	req *pb.CreateUnloadRequest,
) (*pb.CreateUnloadResponse, error) {
	if req.GetAuthor() == "" {
		logger.Error(ctx, "Missing required field: Author")
		return nil, status.Errorf(codes.InvalidArgument, "Author must be provided")
	}

	contextInfo, err := contextinfo.GetContextInfo(ctx)
	if err != nil {
		logger.Error(ctx, "Failed to get context info", logger.WithError(err))
		return nil, status.Errorf(codes.Internal, "Failed to get context info")
	}

	if req.GetAuthor() != contextInfo.Username {
		logger.Error(ctx, "Author does not match the context info")
		return nil, status.Errorf(codes.PermissionDenied, "Author does not match the context info")
	}

	if req.GetIndicator() == pb.Indicator_INDICATOR_UNSPECIFIED {
		logger.Error(ctx, "Invalid indicator provided")
		return nil, status.Errorf(codes.InvalidArgument, "Invalid indicator")
	}

	sortCriteria, err := new(export.SortCriteria).FromProto(req.GetRequest().GetSortCriteria())
	if err != nil {
		logger.Error(ctx, "Failed to extract sort criteria", logger.WithError(err))
		return nil, status.Errorf(codes.InvalidArgument, "Invalid sorting parameters: %v", err)
	}

	searchText := export.SortOption{}
	if req.GetRequest() != nil && req.GetRequest().GetSearchText() != nil {
		searchText = export.SortOption{
			Customer: req.GetRequest().GetSearchText().GetCustomer(),
			Supplier: req.GetRequest().GetSearchText().GetSupplier(),
			ID:       req.GetRequest().GetSearchText().GetId(),
		}
	}

	filter, err := filters.RepackGetIndicatorFilter(
		ctx,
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
		logger.Error(ctx, "Failed to repack request into filter", logger.WithError(err))
		return nil, status.Errorf(codes.InvalidArgument, "Invalid request parameters: %v", err)
	}
	filter.IsFetchAll = req.GetRequest().GetIsFetchAll()

	var unload export.Unload
	unload.FromProto(req, filter)

	unloadID, err := i.svc.CreateUnload(ctx, unload)
	if err != nil {
		logger.Error(ctx, "Failed to create unload", logger.WithError(err))
		return nil, status.Errorf(codes.Internal, "Could not create unload: %v", err)
	}

	return &pb.CreateUnloadResponse{
		UnloadId: unloadID,
	}, nil
}
