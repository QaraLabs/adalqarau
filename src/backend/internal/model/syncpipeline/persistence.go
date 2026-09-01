package syncpipeline

import (
	"errors"
	"time"
)

var ErrLeaseLost = errors.New("sync pipeline lease lost")

type RunMode string

const (
	RunModeIncremental RunMode = "incremental"
	RunModeBackfill    RunMode = "backfill"
)

type Run struct {
	ID     int64
	Mode   RunMode
	SyncTo time.Time
}

type Chunk struct {
	ID          int64
	SyncFrom    time.Time
	SyncTo      time.Time
	CursorAfter int64
	LeaseOwner  string
}

type ArchivalTask struct {
	ID          int64
	FinYear     int32
	CursorAfter int64
	LeaseOwner  string
}

type TenderJob struct {
	TrdBuyID   int64
	LeaseOwner string
}

// SyncPageResult describes the durable progress made by one procurement page.
// It belongs to the pipeline contract rather than either service implementation.
type SyncPageResult struct {
	Done       bool
	NextCursor int64
	Synced     int
	TrdBuyIDs  []int64
}
