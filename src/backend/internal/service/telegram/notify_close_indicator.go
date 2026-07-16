package telegram

import (
	"context"
	"fmt"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/common"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/formatters"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/logger"
)

const unknownStatus = "Неизвестный статус"

const indicatorNotificationTimeout = 250 * time.Millisecond

func (s *Service) getUserActionTopicID() *int {
	if s.topics.UserActions > 0 {
		return &s.topics.UserActions
	}
	return nil
}

func (s *Service) NotifyCloseIndicator(ctx context.Context, updateReq common.UpdateRequest) error {
	const op = "telegram.Service.NotifyCloseIndicator"

	suppress, err := s.shouldSuppressE2ETelegram(ctx, updateReq.Login)
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	if suppress {
		return nil
	}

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
	notifyCtx, cancel := context.WithTimeout(
		context.WithoutCancel(ctx),
		indicatorNotificationTimeout,
	)
	defer cancel()

	err = s.telegram.SendMessage(notifyCtx, message, s.getUserActionTopicID())
	if err != nil {
		logger.Error(ctx, op, logger.WithError(err))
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
