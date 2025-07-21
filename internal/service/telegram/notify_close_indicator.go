package telegram

import (
	"context"
	"fmt"

	"github.com/DACA-Project/daca-api/internal/models"
)

var userActionTopic = 2 //nolint:gochecknoglobals // userActionTopic is the topic ID for user action notifications in Telegram.

const unknownStatus = "Неизвестный статус"

func (s *Service) NotifyCloseIndicator(ctx context.Context, updateReq models.UpdateRequest) error {
	const op = "Service.NotifyCloseIndicator"

	indicatorName := s.getIndicatorName(updateReq.Indicator)
	statusName := s.getIndicatorStatusName(updateReq.Status)

	message := fmt.Sprintf(
		"Логин пользователя: %s\nИндикатор: %s\nID: %d\nСтатус: %s\nВремя: %s",
		updateReq.Login,
		indicatorName,
		updateReq.IndicatorID,
		statusName,
		updateReq.CreatedAt.Format("2006-01-02 15:04:05"),
	)

	if updateReq.Reason != nil && *updateReq.Reason != "" {
		message += fmt.Sprintf("\nПричина: %s", *updateReq.Reason)
	}

	err := s.telegram.SendMessage(ctx, message, &userActionTopic)
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}

func (s *Service) getIndicatorStatusName(status models.IndicatorStatus) string {
	switch status {
	case models.UndefinedStatus:
		return "Не определен"
	case models.InReview:
		return "На рассмотрении"
	case models.InProgress:
		return "В работе"
	case models.Done:
		return "Завершено"
	case models.Cancelled:
		return "Отменено"
	default:
		return unknownStatus
	}
}
