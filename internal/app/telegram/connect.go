package telegram

import (
	"context"
	"fmt"

	telegramPb "github.com/DACA-Project/daca-api/internal/pb/telegram/v1"
	"github.com/DACA-Project/daca-api/internal/tools/contextinfo"
	"github.com/DACA-Project/daca-api/internal/tools/human_error"
	"github.com/rs/zerolog/log"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (s *Service) Connect(
	ctx context.Context,
	req *telegramPb.ConnectRequest,
) (*telegramPb.ConnectResponse, error) {
	const op = "Service.Connect"
	logger := log.With().Str("method", "Connect").Logger()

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

	logger.Info().
		Str("username", contextInfo.Username).
		Str("code", req.GetCode()).
		Msg("Processing telegram connect request")

	// Connect user using the code
	err = s.ConnectUser(ctx, req.GetCode(), contextInfo.Username)
	if err != nil {
		logger.Error().Err(err).Msg("Failed to connect user")
		return nil, status.Error(codes.InvalidArgument, fmt.Sprintf("failed to connect: %v", err))
	}

	logger.Info().
		Str("username", contextInfo.Username).
		Msg("Successfully connected user to telegram")

	return &telegramPb.ConnectResponse{
		Success: true,
		Message: "Успешно подключено к Telegram",
	}, nil
}
