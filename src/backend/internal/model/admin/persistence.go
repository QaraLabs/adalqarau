package admin

import (
	"errors"
	"time"
)

var ErrNotFound = errors.New("admin record not found")

type CompanyReport struct {
	ID                                                          int64
	Bin                                                         string
	ReportDate                                                  time.Time
	RegionsScope, IndicatorsScope, Bucket, ObjectKey, CreatedBy string
	CreatedAt, UpdatedAt                                        time.Time
	IsDeleted                                                   bool
}
type CompanyReportsFilter struct {
	Bin         string
	IsDeleted   *bool
	Page, Limit int32
	Offset      int64
}
type Unload struct {
	ID                              int64
	Author                          string
	Status, Indicator               int32
	URL                             string
	OutputBucket                    string
	OutputKey                       string
	CreatedAt, UpdatedAt            time.Time
	PublicationReconciliationFailed bool
	PublicationObjectID             string
	PublicationAttempts             int32
	PublicationNextRetryAt          *time.Time
}
type UnloadsFilter struct {
	Author      string
	Page, Limit int32
	Offset      int64
}
type StorageObject struct {
	ID          int64
	Bucket, Key string
}

type Indicator string

const (
	IndicatorContractSumIncrease   Indicator = "contract_sum_increase"
	IndicatorPartnershipIntensity  Indicator = "partnership_intensity"
	IndicatorAcceleratedPayments   Indicator = "accelerated_payments"
	IndicatorSuperDumping          Indicator = "super_dumping"
	IndicatorMinimalDumping        Indicator = "minimal_dumping"
	IndicatorJointBidders          Indicator = "joint_bidders"
	IndicatorAnomalousPrices       Indicator = "anomalous_prices"
	IndicatorContractFragmentation Indicator = "contract_fragmentation"
)

type IndicatorAccessFlag struct {
	Indicator      Indicator
	Enabled        bool
	AllowedRoleIDs []int32
	UpdatedAt      *time.Time
}
type SyncRunsFilter struct {
	Status      string
	Page, Limit int32
	Offset      int64
}
type SyncRun struct {
	ID                                                                 int64
	Mode                                                               string
	SyncFrom, SyncTo                                                   time.Time
	Status, ErrorMessage                                               string
	CreatedAt, UpdatedAt                                               time.Time
	CompletedAt                                                        *time.Time
	TotalTasks, PendingTasks, RunningTasks, CompletedTasks, ErrorTasks int64
}
type SyncTasksFilter struct {
	RunID       *int64
	Status      string
	Page, Limit int32
	Offset      int64
}
type SyncTask struct {
	ID, RunID            int64
	SyncFrom, SyncTo     time.Time
	CursorAfter          int64
	Status               string
	Attempts             int32
	LeaseOwner           string
	LeasedUntil          *time.Time
	ContractsSynced      int32
	LastError            string
	CreatedAt, UpdatedAt time.Time
	CompletedAt          *time.Time
}
type ScheduledRunsFilter struct {
	JobName     string
	Status      string
	Page, Limit int32
	Offset      int64
}
type ScheduledRun struct {
	ID                          int64
	JobName, Status             string
	ScheduledAt, AvailableAt    time.Time
	Attempts, MaxAttempts       int32
	LeaseOwner, LastError       string
	LeaseExpiresAt, HeartbeatAt *time.Time
	CreatedAt                   time.Time
	StartedAt, FinishedAt       *time.Time
}
type CronJob struct {
	JobName, Schedule string
	Enabled           bool
	NextRunAt         *time.Time
	LastRun           *ScheduledRun
}
type ProcessHeartbeat struct {
	ProcessName, InstanceID string
	HeartbeatAt             time.Time
}
type ScheduledRunQueueHealth struct {
	PendingCount, TerminalFailureCount int64
	OldestPendingAgeSeconds            int64
	OldestPendingAt                    *time.Time
	Processes                          []ProcessHeartbeat
}
