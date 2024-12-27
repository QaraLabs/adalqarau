package unload_excel

import (
	"context"

	pb "github.com/DACA-Project/daca-api/internal/api/unload_excel"
	"github.com/DACA-Project/daca-api/internal/models"
	log "github.com/sirupsen/logrus"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (s *Implementation) CreateUnload(ctx context.Context, req *pb.CreateUnloadRequest) (*pb.CreateUnloadResponse, error) {
	if req.Author == "" {
		log.Error("Missing required fields in CreateUnloadRequest")
		return nil, status.Errorf(codes.InvalidArgument, "Author must be provided")
	}

	unload := repackProtoToUnload(req)

	unloadID, err := s.svc.CreateUnload(ctx, unload)
	if err != nil {
		log.WithError(err).Error("Failed to create unload")
		return nil, status.Errorf(codes.Internal, "Could not create unload: %v", err)
	}

	return &pb.CreateUnloadResponse{
		UnloadId: unloadID,
	}, nil
}

func repackProtoToUnload(req *pb.CreateUnloadRequest) models.Unload {
	return models.Unload{
		Priority:  int32(req.Priority),
		Status:    models.UnloadStatusCreated,
		Author:    req.Author,
		Indicator: models.Indicator(req.Indicator),
		Request: models.GetIndicatorFilter{
			Page:       req.Request.Page,
			Limit:      req.Request.Limit,
			IsFetchAll: req.Request.IsFetchAll,
			SearchText: req.Request.SearchText,
		},
	}
}
