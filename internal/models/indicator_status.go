package models

import "time"

type IndicatorStatus int

const (
	UndefinedStatus IndicatorStatus = iota
	InReview
	InProgress
	Done
	Cancelled
)

func (s IndicatorStatus) String() string {
	return [...]string{"Не определен", "На рассмотрении", "В работе", "Завершено", "Отменено"}[s]
}

type UpdateRequest struct {
	Indicator   Indicator       `json:"indicator"`
	IndicatorID int64           `json:"indicator_id"`
	Status      IndicatorStatus `json:"status"`
	Login       string          `json:"login"`
	CreatedAt   time.Time       `json:"created_at"`
	Reason      *string         `json:"reason"`
}

func GetUpdateRequest(
	indicator Indicator,
	indicatorID int64,
	status int,
	login string,
	createdAt time.Time,
	reason string,
) UpdateRequest {
	var reasonStr *string
	if reason == "" {
		reasonStr = nil
	} else {
		reasonStr = &reason
	}
	return UpdateRequest{
		Indicator:   indicator,
		IndicatorID: indicatorID,
		Status:      IndicatorStatus(status),
		Login:       login,
		CreatedAt:   createdAt,
		Reason:      reasonStr,
	}
}
