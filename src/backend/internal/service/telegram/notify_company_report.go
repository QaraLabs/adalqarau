package telegram

import (
	"context"
	"fmt"
	"strings"

	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/logger"
)

func (s *Service) NotifyCompanyReportGenerated(
	ctx context.Context,
	username string,
	bin string,
	url string,
) error {
	const op = "telegram.Service.NotifyCompanyReportGenerated"

	suppress, err := s.shouldSuppressE2ETelegram(ctx, username)
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	if suppress {
		return nil
	}

	login := strings.TrimSpace(username)
	if login == "" {
		login = "system"
	}

	b := strings.TrimSpace(bin)
	reportURL := strings.TrimSpace(url)

	adminMessage := fmt.Sprintf(
		"Логин пользователя: %s\nТип выгрузки: Отчет по компании\nБИН: %s\nСсылка на выгрузку: %s",
		login,
		b,
		reportURL,
	)

	if err = s.telegram.SendMessage(ctx, adminMessage, s.getUnloadTopicID()); err != nil {
		return fmt.Errorf("%s: send admin notification: %w", op, err)
	}

	userMessage := fmt.Sprintf(
		"✅ Ваш отчет по компании завершен!\n\n"+
			"БИН: %s\n"+
			"Статус: Завершен\n"+
			"Ссылка для скачивания: %s",
		b,
		reportURL,
	)

	if notifyErr := s.SendNotificationToUser(ctx, login, userMessage); notifyErr != nil {
		logger.Warn(
			ctx,
			"Failed to send company report notification to user",
			logger.WithError(notifyErr),
			logger.WithSafeString("username", login),
			logger.WithSafeString("bin", b),
		)
	}

	return nil
}
