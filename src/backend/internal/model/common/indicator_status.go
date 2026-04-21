package common

import (
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
)

type IndicatorStatus int

const (
	UndefinedStatus IndicatorStatus = iota
	InReview
	InProgress
	Done
	Cancelled
)

// Participant count constants for FrequentCobidders indicator.
const (
	ParticipantCountPairs      int32 = 2 // Pairs of co-bidders
	ParticipantCountTriples    int32 = 3 // Triples of co-bidders
	ParticipantCountQuadruples int32 = 4 // Quadruples of co-bidders
)

func (s IndicatorStatus) String() string {
	return [...]string{"Не определен", "На рассмотрении", "В работе", "Завершено", "Отменено"}[s]
}

type UpdateRequest struct {
	Indicator        export.Indicator `json:"indicator"`
	IndicatorID      int64            `json:"indicator_id"`
	Status           IndicatorStatus  `json:"status"`
	Login            string           `json:"login"`
	CreatedAt        time.Time        `json:"created_at"`
	Reason           *string          `json:"reason"`
	AssignedTo       *string          `json:"assigned_to"`
	ParticipantCount int32            `json:"participant_count,omitempty"` // For FrequentCobidders: 2, 3, or 4
}

func GetUpdateRequest(
	indicator export.Indicator,
	indicatorID int64,
	status int,
	login string,
	createdAt time.Time,
	reason string,
	assignedTo string,
) UpdateRequest {
	var reasonStr *string
	if reason == "" {
		reasonStr = nil
	} else {
		reasonStr = &reason
	}
	var assignedToStr *string
	if assignedTo == "" {
		assignedToStr = nil
	} else {
		assignedToStr = &assignedTo
	}
	return UpdateRequest{
		Indicator:   indicator,
		IndicatorID: indicatorID,
		Status:      IndicatorStatus(status),
		Login:       login,
		CreatedAt:   createdAt,
		Reason:      reasonStr,
		AssignedTo:  assignedToStr,
	}
}
