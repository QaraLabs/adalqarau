package telegram

import (
	"context"
	"fmt"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
)

const unknownStatus = "Неизвестный статус"

func (s *Service) getUnloadTopicID() *int {
	if s.topics.Unloads > 0 {
		return &s.topics.Unloads
	}
	return nil
}

func (s *Service) NotifyUnloadCreated(ctx context.Context, unload export.Unload) error {
	const op = "telegram.Service.NotifyUnloadCreated"

	suppress, err := s.shouldSuppressE2ETelegram(ctx, unload.Author)
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	if suppress {
		return nil
	}

	indicatorName := unload.Indicator.GetIndicatorName()
	statusName := s.getStatusName(unload.Status)

	message := fmt.Sprintf(
		"Логин пользователя: %s\nИндикатор: %s\nСтатус: %s",
		unload.Author,
		indicatorName,
		statusName,
	)

	err = s.telegram.SendMessage(ctx, message, s.getUnloadTopicID())
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}

func (s *Service) NotifyUnloadCompleted(ctx context.Context, unload export.Unload) error {
	const op = "telegram.Service.NotifyUnloadCompleted"

	suppress, err := s.shouldSuppressE2ETelegram(ctx, unload.Author)
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	if suppress {
		return nil
	}

	indicatorName := unload.Indicator.GetIndicatorName()
	statusName := s.getStatusName(unload.Status)

	message := fmt.Sprintf(
		"Логин пользователя: %s\nИндикатор: %s\nСтатус: %s\nСсылка на выгрузку: %s",
		unload.Author,
		indicatorName,
		statusName,
		unload.URL,
	)

	err = s.telegram.SendMessage(ctx, message, s.getUnloadTopicID())
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}

func (s *Service) NotifyUserUnloadCompleted(ctx context.Context, unload export.Unload) error {
	const op = "telegram.Service.NotifyUserUnloadCompleted"

	suppress, err := s.shouldSuppressE2ETelegram(ctx, unload.Author)
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	if suppress {
		return nil
	}

	indicatorName := unload.Indicator.GetIndicatorName()
	statusName := s.getStatusName(unload.Status)

	var message string
	switch unload.Status {
	case export.UnloadStatusCompleted:
		message = fmt.Sprintf(
			"✅ Ваша выгрузка завершена!\n\n"+
				"Индикатор: %s\n"+
				"Статус: %s\n"+
				"Ссылка для скачивания: %s",
			indicatorName,
			statusName,
			unload.URL,
		)
	case export.UnloadStatusFailed:
		message = fmt.Sprintf(
			"❌ Ошибка при обработке выгрузки!\n\n"+
				"Индикатор: %s\n"+
				"Статус: %s\n"+
				"Обратитесь к администратору для решения проблемы.",
			indicatorName,
			statusName,
		)
	case export.UnloadStatusCanceled:
		message = fmt.Sprintf(
			"🚫 Выгрузка отменена\n\n"+
				"Индикатор: %s\n"+
				"Статус: %s",
			indicatorName,
			statusName,
		)
	case export.UnloadStatusUnknown, export.UnloadStatusCreated, export.UnloadStatusInProgress:
		message = fmt.Sprintf(
			"📋 Обновление статуса выгрузки\n\n"+
				"Индикатор: %s\n"+
				"Статус: %s",
			indicatorName,
			statusName,
		)
	}

	err = s.SendNotificationToUser(ctx, unload.Author, message)
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}

func (s *Service) getStatusName(status export.Status) string {
	switch status {
	case export.UnloadStatusCreated:
		return "Создана"
	case export.UnloadStatusInProgress:
		return "В обработке"
	case export.UnloadStatusCompleted:
		return "Завершена"
	case export.UnloadStatusFailed:
		return "Ошибка"
	case export.UnloadStatusCanceled:
		return "Отменена"
	case export.UnloadStatusUnknown:
		return unknownStatus
	default:
		return unknownStatus
	}
}
