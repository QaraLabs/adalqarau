package telegram

import (
	"context"
	"fmt"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/common"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/formatters"
)

const unknownStatus = "Неизвестный статус"

func (s *Service) getUserActionTopicID() *int {
	if s.topics.UserActions > 0 {
		return &s.topics.UserActions
	}
	return nil
}

func (s *Service) NotifyCloseIndicator(ctx context.Context, updateReq common.UpdateRequest) error {
	const op = "Service.NotifyCloseIndicator"

	indicatorName := updateReq.Indicator.GetIndicatorName()
	statusName := s.getIndicatorStatusName(updateReq.Status)

	message := fmt.Sprintf(
		"Логин пользователя: %s\nИндикатор: %s\nID: %d\nСтатус: %s\nВремя: %s",
		updateReq.Login,
		indicatorName,
		updateReq.IndicatorID,
		statusName,
		formatters.FormatTimeInKazakhstanTZ(updateReq.CreatedAt),
	)

	if updateReq.Reason != nil && *updateReq.Reason != "" {
		message += fmt.Sprintf("\nПричина: %s", *updateReq.Reason)
	}

	err := s.telegram.SendMessage(ctx, message, s.getUserActionTopicID())
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}

func (s *Service) getIndicatorStatusName(status common.IndicatorStatus) string {
	switch status {
	case common.UndefinedStatus:
		return "Не определен"
	case common.InReview:
		return "На рассмотрении"
	case common.InProgress:
		return "В работе"
	case common.Done:
		return "Завершено"
	case common.Cancelled:
		return "Отменено"
	default:
		return unknownStatus
	}
}
