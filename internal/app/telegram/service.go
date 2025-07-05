package telegram

import (
	"context"

	"github.com/DACA-Project/daca-api/internal/models"
)

type NotificationService interface {
	NotifyUnloadCreated(ctx context.Context, unload models.Unload) error
	NotifyUnloadCompleted(ctx context.Context, unload models.Unload) error
}

type Service struct {
	telegramService NotificationService
}

func New(telegramService NotificationService) *Service {
	return &Service{
		telegramService: telegramService,
	}
}

func (s *Service) NotifyUnloadCreated(ctx context.Context, unload models.Unload) error {
	return s.telegramService.NotifyUnloadCreated(ctx, unload)
}

func (s *Service) NotifyUnloadCompleted(ctx context.Context, unload models.Unload) error {
	return s.telegramService.NotifyUnloadCompleted(ctx, unload)
}
