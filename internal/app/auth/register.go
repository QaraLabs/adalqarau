package auth

import (
	"context"
	"errors"

	pb "github.com/DACA-Project/daca-api/internal/api/auth"
	"github.com/DACA-Project/daca-api/internal/models"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (s *Implementation) Register(
	ctx context.Context,
	req *pb.RegisterRequest,
) (*pb.RegisterResponse, error) {
	user := models.User{
		Username: req.GetUsername(),
		Password: req.GetPassword(),
		Name:     req.GetName(),
		Regions:  req.GetRegions(),
	}
	token, err := s.svc.Register(ctx, user)
	if err != nil {
		if errors.Is(err, models.ErrUserAlreadyExists) {
			return nil, status.Errorf(codes.AlreadyExists, "User already exists")
		}
		return nil, status.Errorf(codes.Internal, "Failed to register user")
	}

	return &pb.RegisterResponse{
		AccessToken:  token.AccessToken,
		RefreshToken: token.RefreshToken,
		ExpiresIn:    token.ExpiresIn,
		Regions:      user.Regions,
		Username:     user.Username,
		Name:         user.Name,
	}, nil
}
