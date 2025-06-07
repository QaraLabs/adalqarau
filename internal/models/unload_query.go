package models

import (
	"encoding/json"
	"time"
)

type Unload struct {
	ID          int64              `json:"id"`
	Priority    int32              `json:"priority"`
	Status      Status             `json:"status"`
	URL         string             `json:"url"`
	Author      string             `json:"author"`
	CreatedAt   time.Time          `json:"created_at"`
	UpdatedAt   time.Time          `json:"updated_at"`
	CompletedAt *time.Time         `json:"completed_at"`
	Request     GetIndicatorFilter `json:"request"`
	Indicator   Indicator          `json:"indicator"`
}

func (u *Unload) ToRequestJSONB() ([]byte, error) {
	return json.Marshal(u.Request)
}

func (u *Unload) FromRequestJSONB(data []byte) error {
	return json.Unmarshal(data, &u.Request)
}

type Status int32

const (
	UnloadStatusUnknown Status = iota
	UnloadStatusCreated
	UnloadStatusInProgress
	UnloadStatusCompleted
	UnloadStatusFailed
	UnloadStatusCanceled
)

type Indicator int32

const (
	IndicatorUnknown Indicator = iota
	IndicatorContractDiff
	IndicatorCustomerSupplierPairs
	IndicatorProblematicContracts
	IndicatorAllIndicators
	IndicatorDumpingContracts
)
