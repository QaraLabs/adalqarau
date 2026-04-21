package telegram

import (
	"context"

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

type Service struct {
	telegramService NotificationService
}

// Ensure Service implements the Connect handler interface.
var _ telegramv1connect.TelegramServiceHandler = (*Service)(nil)

func New(telegramService NotificationService) *Service {
	return &Service{
		telegramService: telegramService,
	}
}

func (i *Service) NotifyUnloadCreated(ctx context.Context, unload export.Unload) error {
	return i.telegramService.NotifyUnloadCreated(ctx, unload)
}

func (i *Service) NotifyUnloadCompleted(ctx context.Context, unload export.Unload) error {
	return i.telegramService.NotifyUnloadCompleted(ctx, unload)
}

func (i *Service) GenerateConnectCode(ctx context.Context, telegramID int64) (string, error) {
	return i.telegramService.GenerateConnectCode(ctx, telegramID)
}

func (i *Service) ConnectUser(ctx context.Context, code string, username string) error {
	return i.telegramService.ConnectUser(ctx, code, username)
}

func (i *Service) NotifyUserUnloadCompleted(ctx context.Context, unload export.Unload) error {
	return i.telegramService.NotifyUserUnloadCompleted(ctx, unload)
}

func (i *Service) NotifyCompanyReportGenerated(
	ctx context.Context,
	username string,
	bin string,
	url string,
) error {
	return i.telegramService.NotifyCompanyReportGenerated(ctx, username, bin, url)
}
