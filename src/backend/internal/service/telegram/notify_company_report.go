package telegram

import (
	"context"
	"fmt"
	"strings"

	"github.com/QaraLabs/adalqarau/src/backend/internal/infrastructure/logging"
)

func (s *Service) NotifyCompanyReportGenerated(
	ctx context.Context,
	username string,
	bin string,
	url string,
) error {
	const op = "telegram.Service.NotifyCompanyReportGenerated"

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

	if err := s.telegram.SendMessage(ctx, adminMessage, s.getUnloadTopicID()); err != nil {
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
		s.logger.WarnContext(
			ctx,
			"Failed to send company report notification to user",
			logging.WithError(notifyErr),
			logging.WithSafeString("username", login),
			logging.WithSafeString("bin", b),
		)
	}

	return nil
}
