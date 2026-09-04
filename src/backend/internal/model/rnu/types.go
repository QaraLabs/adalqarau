package rnu

import "time"

type Entry struct {
	SourceEntryID  string
	RNUID          int64
	SupplierBIN    string
	SupplierNameRu string
	SupplierNameKk string
	ReasonID       int64
	SourceSystemID int64
	StartDate      *time.Time
	EndDate        *time.Time
	IndexDate      *time.Time
}

type Status int

const (
	StatusActive Status = iota + 1
	StatusExpired
)

func (e Entry) Status(now time.Time) Status {
	if e.EndDate != nil && e.EndDate.Before(now) {
		return StatusExpired
	}
	return StatusActive
}
