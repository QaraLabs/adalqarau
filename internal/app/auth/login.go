package auth

import (
	"context"

	pb "github.com/DACA-Project/daca-api/internal/api/auth"
	"github.com/DACA-Project/daca-api/internal/models"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (s *Implementation) Login(
	ctx context.Context,
	req *pb.LoginRequest,
) (*pb.LoginResponse, error) {
	token, user, err := s.svc.Login(ctx, models.User{
		Username: req.GetUsername(),
		Password: req.GetPassword(),
	})
	if err != nil {
		return nil, status.Errorf(codes.Unauthenticated, "Invalid username or password")
	}

	return &pb.LoginResponse{
		AccessToken:  token.AccessToken,
		RefreshToken: token.RefreshToken,
		ExpiresIn:    token.ExpiresIn,
		Regions:      user.Regions,
		Username:     user.Username,
		Name:         user.Name,
	}, nil
}
