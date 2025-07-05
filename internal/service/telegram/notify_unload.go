package telegram

import (
	"context"
	"fmt"

	"github.com/DACA-Project/daca-api/internal/models"
)

var unloadTopic = 4 //nolint:gochecknoglobals // unloadTopic is the topic ID for unload notifications in Telegram.

func (s *Service) NotifyUnloadCreated(ctx context.Context, unload models.Unload) error {
	indicatorName := s.getIndicatorName(unload.Indicator)
	statusName := s.getStatusName(unload.Status)

	message := fmt.Sprintf(
		"Логин пользователя: %s\nИндикатор: %s\nСтатус: %s",
		unload.Author,
		indicatorName,
		statusName,
	)

	return s.telegram.SendMessage(ctx, message, &unloadTopic)
}

func (s *Service) NotifyUnloadCompleted(ctx context.Context, unload models.Unload) error {
	indicatorName := s.getIndicatorName(unload.Indicator)
	statusName := s.getStatusName(unload.Status)

	message := fmt.Sprintf(
		"Логин пользователя: %s\nИндикатор: %s\nСтатус: %s\nСсылка на выгрузку: %s",
		unload.Author,
		indicatorName,
		statusName,
		unload.URL,
	)

	return s.telegram.SendMessage(ctx, message, &unloadTopic)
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
	case models.IndicatorAllIndicators:
		return "Все индикаторы"
	case models.IndicatorUnknown:
		return "Неизвестный индикатор"
	default:
		return "Неизвестный индикатор"
	}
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
		return "Неизвестный статус"
	default:
		return "Неизвестный статус"
	}
}
