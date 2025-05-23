package auth

import (
	"context"

	pb "github.com/DACA-Project/daca-api/internal/api/auth"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (s *Implementation) ValidateToken(
	ctx context.Context,
	req *pb.ValidateTokenRequest,
) (*pb.ValidateTokenResponse, error) {
	valid, user, expiresAt, err := s.svc.ValidateToken(ctx, req.GetAccessToken())
	if err != nil {
		return nil, status.Errorf(codes.Internal, "Failed to validate token")
	}

	return &pb.ValidateTokenResponse{
		Valid:     valid,
		Username:  user.Username,
		ExpiresAt: expiresAt,
		Regions:   user.Regions,
		Name:      user.Name,
	}, nil
}
