package contract_diff

import (
	"context"

	pb "github.com/DACA-Project/daca-api/internal/api/auth"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (s *Implementation) ValidateToken(ctx context.Context, req *pb.ValidateTokenRequest) (*pb.ValidateTokenResponse, error) {
	valid, username, err := s.svc.ValidateToken(req.Token)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "Failed to validate token")
	}

	return &pb.ValidateTokenResponse{
		Valid:    valid,
		Username: username,
	}, nil
}
