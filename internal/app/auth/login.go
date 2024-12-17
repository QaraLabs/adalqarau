package auth

import (
	"context"

	pb "github.com/DACA-Project/daca-api/internal/api/auth"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (s *Implementation) Login(ctx context.Context, req *pb.LoginRequest) (*pb.LoginResponse, error) {
	accessToken, refreshToken, expiresIn, err := s.svc.Login(req.Username, req.Password)
	if err != nil {
		return nil, status.Errorf(codes.Unauthenticated, "Invalid username or password")
	}

	return &pb.LoginResponse{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		ExpiresIn:    expiresIn,
	}, nil
}
