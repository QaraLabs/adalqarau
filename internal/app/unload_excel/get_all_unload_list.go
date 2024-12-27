package unload_excel

import (
	"context"

	pb "github.com/DACA-Project/daca-api/internal/api/unload_excel"
	log "github.com/sirupsen/logrus"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (s *Implementation) GetAllUnloadList(ctx context.Context, req *pb.GetAllUnloadListRequest) (*pb.GetAllUnloadListResponse, error) {

	unloads, err := s.svc.GetUnloadList(ctx)
	if err != nil {
		log.WithError(err).Error("Failed to retrieve unload list")
		return nil, status.Errorf(codes.Internal, "Could not fetch unload list: %v", err)
	}

	var unloadInfos []*pb.UnloadInfo
	for _, unload := range unloads {
		unloadInfos = append(unloadInfos, mapUnloadToProto(unload))
	}

	return &pb.GetAllUnloadListResponse{
		Unloads: unloadInfos,
	}, nil
}
