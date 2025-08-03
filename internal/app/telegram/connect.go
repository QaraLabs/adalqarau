package telegram

import (
	"context"
	"fmt"

	"github.com/DACA-Project/daca-api/internal/tools/logger"

	telegramPb "github.com/DACA-Project/daca-api/internal/pb/telegram/v1"
	"github.com/DACA-Project/daca-api/internal/tools/contextinfo"
	"github.com/DACA-Project/daca-api/internal/tools/human_error"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (s *Service) Connect(
	ctx context.Context,
	req *telegramPb.ConnectRequest,
) (*telegramPb.ConnectResponse, error) {
	const op = "Service.Connect"

	if req.GetCode() == "" {
		return nil, human_error.BadRequest(
			fmt.Errorf("%s: code is empty", op),
			"Код не может быть пустым",
		)
	}

	// Extract username from JWT token
	contextInfo, err := contextinfo.GetContextInfo(ctx)
	if err != nil {
		return nil, status.Error(codes.Unauthenticated, "user not authenticated")
	}

	if contextInfo.Username == "" {
		return nil, status.Error(codes.Unauthenticated, "user not authenticated")
	}

	logger.Info(ctx, "Processing telegram connect request",
		logger.WithString("username", contextInfo.Username),
		logger.WithString("code", req.GetCode()))

	// Connect user using the code
	err = s.ConnectUser(ctx, req.GetCode(), contextInfo.Username)
	if err != nil {
		logger.Error(ctx, "Failed to connect user", logger.WithError(err))
		return nil, status.Error(codes.InvalidArgument, fmt.Sprintf("failed to connect: %v", err))
	}

	logger.Info(ctx, "Successfully connected user to telegram",
		logger.WithString("username", contextInfo.Username))

	return &telegramPb.ConnectResponse{
		Success: true,
		Message: "Успешно подключено к Telegram",
	}, nil
}
