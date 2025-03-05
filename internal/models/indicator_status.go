package models

type IndicatorStatus int

const (
	UndefinedStatus IndicatorStatus = iota
	InReview
	InProgress
	Done
	Cancelled
)

type UpdateRequest struct {
	ID              int64           `json:"id"`
	IndicatorStatus IndicatorStatus `json:"indicator_status"`
	Reason          *string         `json:"reason"`
}

func GetUpdateRequest(id int64, indicatorStatus IndicatorStatus, reason *string) UpdateRequest {
	return UpdateRequest{
		ID:              id,
		IndicatorStatus: indicatorStatus,
		Reason:          reason,
	}
}
