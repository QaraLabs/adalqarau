package telegram

import (
	"context"
	"fmt"

	"github.com/DACA-Project/daca-api/internal/model/export"
)

var unloadTopic = 4 //nolint:gochecknoglobals // unloadTopic is the topic ID for unload notifications in Telegram.

func (s *Service) NotifyUnloadCreated(ctx context.Context, unload export.Unload) error {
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

func (s *Service) NotifyUnloadCompleted(ctx context.Context, unload export.Unload) error {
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

func (s *Service) getIndicatorName(indicator export.Indicator) string {
	switch indicator {
	case export.IndicatorContractDiff:
		return "Увеличение суммы договора"
	case export.IndicatorCustomerSupplierPairs:
		return "Анализ интенсивности партнерства"
	case export.IndicatorProblematicContracts:
		return "Ускоренное согласование оплаты"
	case export.IndicatorDumpingContracts:
		return "Сверх демпинговые договора"
	case export.IndicatorMinimalDumpingContracts:
		return "Минимальные демпинговые договора"
	case export.IndicatorAllIndicators:
		return "Все индикаторы"
	case export.IndicatorUnknown:
		return "Неизвестный индикатор"
	default:
		return "Неизвестный индикатор"
	}
}

func (s *Service) NotifyUserUnloadCompleted(ctx context.Context, unload export.Unload) error {
	const op = "Service.NotifyUserUnloadCompleted"

	indicatorName := s.getIndicatorName(unload.Indicator)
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

	err := s.SendNotificationToUser(ctx, unload.Author, message)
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
