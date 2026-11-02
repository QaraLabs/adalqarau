package telegram

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/QaraLabs/adalqarau/src/backend/internal/infrastructure/logging"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
	"github.com/QaraLabs/adalqarau/src/backend/internal/pb/telegram/v1/telegramv1connect"
)

type NotificationService interface {
	NotifyUnloadCreated(ctx context.Context, unload export.Unload) error
	NotifyUnloadCompleted(ctx context.Context, unload export.Unload) error
	NotifyUserUnloadCompleted(ctx context.Context, unload export.Unload) error
	NotifyCompanyReportGenerated(ctx context.Context, username, bin, url string) error
	GenerateConnectCode(ctx context.Context, telegramID int64) (string, error)
	ConnectUser(ctx context.Context, code string, username string) error
}

type Handler struct {
	logger          *slog.Logger
	telegramService NotificationService
}

// Ensure Handler implements the Connect handler interface.
var _ telegramv1connect.TelegramServiceHandler = (*Handler)(nil)

func NewHandler(logger *slog.Logger, telegramService NotificationService) *Handler {
	return &Handler{
		logger:          logging.Required(logger),
		telegramService: telegramService,
	}
}

func (i *Handler) NotifyUnloadCreated(ctx context.Context, unload export.Unload) error {
	const op = "telegram.Service.NotifyUnloadCreated"

	if err := i.telegramService.NotifyUnloadCreated(ctx, unload); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}

func (i *Handler) NotifyUnloadCompleted(ctx context.Context, unload export.Unload) error {
	const op = "telegram.Service.NotifyUnloadCompleted"

	if err := i.telegramService.NotifyUnloadCompleted(ctx, unload); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}

func (i *Handler) GenerateConnectCode(ctx context.Context, telegramID int64) (string, error) {
	const op = "telegram.Service.GenerateConnectCode"

	code, err := i.telegramService.GenerateConnectCode(ctx, telegramID)
	if err != nil {
		return "", fmt.Errorf("%s: %w", op, err)
	}

	return code, nil
}

func (i *Handler) ConnectUser(ctx context.Context, code string, username string) error {
	const op = "telegram.Service.ConnectUser"

	if err := i.telegramService.ConnectUser(ctx, code, username); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}

func (i *Handler) NotifyUserUnloadCompleted(ctx context.Context, unload export.Unload) error {
	const op = "telegram.Service.NotifyUserUnloadCompleted"

	if err := i.telegramService.NotifyUserUnloadCompleted(ctx, unload); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}

func (i *Handler) NotifyCompanyReportGenerated(
	ctx context.Context,
	username string,
	bin string,
	url string,
) error {
	const op = "telegram.Service.NotifyCompanyReportGenerated"

	if err := i.telegramService.NotifyCompanyReportGenerated(ctx, username, bin, url); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}
