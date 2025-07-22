package telegram

import (
	"context"
	"fmt"

	"github.com/DACA-Project/daca-api/internal/models"
)

var unloadTopic = 4 //nolint:gochecknoglobals // unloadTopic is the topic ID for unload notifications in Telegram.

func (s *Service) NotifyUnloadCreated(ctx context.Context, unload models.Unload) error {
	const op = "Service.NotifyUnloadCreated"

	indicatorName := s.getIndicatorName(unload.Indicator)
	statusName := s.getStatusName(unload.Status)

	message := fmt.Sprintf(
		"Логин пользователя: %s\nИндикатор: %s\nСтатус: %s",
		unload.Author,
		indicatorName,
		statusName,
	)

	err := s.telegram.SendMessage(ctx, message, &unloadTopic)
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}

func (s *Service) NotifyUnloadCompleted(ctx context.Context, unload models.Unload) error {
	const op = "Service.NotifyUnloadCompleted"

	indicatorName := s.getIndicatorName(unload.Indicator)
	statusName := s.getStatusName(unload.Status)

	message := fmt.Sprintf(
		"Логин пользователя: %s\nИндикатор: %s\nСтатус: %s\nСсылка на выгрузку: %s",
		unload.Author,
		indicatorName,
		statusName,
		unload.URL,
	)

	err := s.telegram.SendMessage(ctx, message, &unloadTopic)
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}

func (s *Service) getIndicatorName(indicator models.Indicator) string {
	switch indicator {
	case models.IndicatorContractDiff:
		return "Увеличение суммы договора"
	case models.IndicatorCustomerSupplierPairs:
		return "Анализ интенсивности партнерства"
	case models.IndicatorProblematicContracts:
		return "Ускоренное согласование оплаты"
	case models.IndicatorDumpingContracts:
		return "Сверх демпинговые договора"
	case models.IndicatorMinimalDumpingContracts:
		return "Минимальные демпинговые договора"
	case models.IndicatorAllIndicators:
		return "Все индикаторы"
	case models.IndicatorUnknown:
		return "Неизвестный индикатор"
	default:
		return "Неизвестный индикатор"
	}
}

func (s *Service) NotifyUserUnloadCompleted(ctx context.Context, unload models.Unload) error {
	const op = "Service.NotifyUserUnloadCompleted"

	indicatorName := s.getIndicatorName(unload.Indicator)
	statusName := s.getStatusName(unload.Status)

	var message string
	switch unload.Status {
	case models.UnloadStatusCompleted:
		message = fmt.Sprintf(
			"✅ Ваша выгрузка завершена!\n\n"+
				"Индикатор: %s\n"+
				"Статус: %s\n"+
				"Ссылка для скачивания: %s",
			indicatorName,
			statusName,
			unload.URL,
		)
	case models.UnloadStatusFailed:
		message = fmt.Sprintf(
			"❌ Ошибка при обработке выгрузки!\n\n"+
				"Индикатор: %s\n"+
				"Статус: %s\n"+
				"Обратитесь к администратору для решения проблемы.",
			indicatorName,
			statusName,
		)
	case models.UnloadStatusCanceled:
		message = fmt.Sprintf(
			"🚫 Выгрузка отменена\n\n"+
				"Индикатор: %s\n"+
				"Статус: %s",
			indicatorName,
			statusName,
		)
	case models.UnloadStatusUnknown, models.UnloadStatusCreated, models.UnloadStatusInProgress:
		message = fmt.Sprintf(
			"📋 Обновление статуса выгрузки\n\n"+
				"Индикатор: %s\n"+
				"Статус: %s",
			indicatorName,
			statusName,
		)
	}

	err := s.SendNotificationToUser(ctx, unload.Author, message)
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}

func (s *Service) getStatusName(status models.Status) string {
	switch status {
	case models.UnloadStatusCreated:
		return "Создана"
	case models.UnloadStatusInProgress:
		return "В обработке"
	case models.UnloadStatusCompleted:
		return "Завершена"
	case models.UnloadStatusFailed:
		return "Ошибка"
	case models.UnloadStatusCanceled:
		return "Отменена"
	case models.UnloadStatusUnknown:
		return unknownStatus
	default:
		return unknownStatus
	}
}
