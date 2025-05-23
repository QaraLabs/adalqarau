package models

import (
	"encoding/json"
	"time"
)

type Unload struct {
	ID          int64
	Priority    int32
	Status      Status
	URL         string
	Author      string
	CreatedAt   time.Time
	UpdatedAt   time.Time
	CompletedAt *time.Time
	Request     GetIndicatorFilter
	Indicator   Indicator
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
