package telegram

import (
	"context"
	"fmt"
	"strings"
)

func (s *Service) NotifyCompanyReportGenerated(
	ctx context.Context,
	username string,
	bin string,
	url string,
) error {
	const op = "Service.NotifyCompanyReportGenerated"

	login := strings.TrimSpace(username)
	if login == "" {
		login = "system"
	}

	message := fmt.Sprintf(
		"Логин пользователя: %s\nТип выгрузки: Отчет по компании\nБИН: %s\nСсылка на выгрузку: %s",
		login,
		strings.TrimSpace(bin),
		strings.TrimSpace(url),
	)

	if err := s.telegram.SendMessage(ctx, message, s.getUnloadTopicID()); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}
