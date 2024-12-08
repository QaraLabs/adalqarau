package contract_diff

import (
	"context"

	pb "github.com/DACA-Project/daca-api/internal/api/auth"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (s *Implementation) Login(ctx context.Context, req *pb.LoginRequest) (*pb.LoginResponse, error) {
	token, err := s.svc.Login(req.Username, req.Password)
	if err != nil {
		return nil, status.Errorf(codes.Unauthenticated, "Failed to login")
	}

	return &pb.LoginResponse{
		Token: token,
	}, nil
}
