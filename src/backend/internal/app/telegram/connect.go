package telegram

import (
	"context"
	"errors"
	"log/slog"
	"unicode/utf8"

	"connectrpc.com/connect"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/apperror"
	telegramPb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/telegram/v1"
	context_info "github.com/QaraLabs/adalqarau/src/backend/internal/tools/context_info"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/logger"
)

func (i *Service) Connect(
	ctx context.Context,
	req *connect.Request[telegramPb.ConnectRequest],
) (*connect.Response[telegramPb.ConnectResponse], error) {
	const op = "telegram.Service.Connect"

	if utf8.RuneCountInString(req.Msg.GetCode()) != 6 {
		return nil, apperror.BadRequest(
			errors.New("connection code must contain 6 characters"),
			apperror.ReasonInvalidConnectionCode,
		)
	}

	contextInfo, err := context_info.GetContextInfo(ctx)
	if err != nil {
		return nil, apperror.Unauthorized(err, apperror.ReasonUserNotAuthenticated)
	}

	if contextInfo.Username == "" {
		return nil, apperror.Unauthorized(nil, apperror.ReasonUserNotAuthenticated)
	}

	logger.Info(ctx, "Processing telegram connect request",
		slog.String("username", contextInfo.Username))

	err = i.ConnectUser(ctx, req.Msg.GetCode(), contextInfo.Username)
	if err != nil {
		logger.Error(ctx, "Failed to connect user", logger.WithError(err))
		return nil, apperror.Wrap(
			op,
			err,
			apperror.ReasonTelegramConnectFailed,
			apperror.BadRequest,
		)
	}

	logger.Info(ctx, "Successfully connected user to telegram",
		slog.String("username", contextInfo.Username))

	return connect.NewResponse(&telegramPb.ConnectResponse{
		Success: true,
		Message: "Успешно подключено к Telegram",
	}), nil
}
