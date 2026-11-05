package syncpipeline

import "time"

// TenderObservation ties a tender to the newest source contract update that
// caused it to be observed. A zero ObservedAt marks a tender observed on a page
// that carries no update time.
type TenderObservation struct {
	TrdBuyID   int64
	ObservedAt time.Time
}

// SyncPageResult describes the durable progress made by one procurement page.
// It belongs to the pipeline contract rather than either service implementation.
type SyncPageResult struct {
	Done               bool
	NextCursor         int64
	Synced             int
	TrdBuyIDs          []int64
	TenderObservations []TenderObservation
}
