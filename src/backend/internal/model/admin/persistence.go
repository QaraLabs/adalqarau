package admin

import (
	"errors"
	"time"
)

var ErrNotFound = errors.New("admin record not found")

// ErrInvalidCursor reports a page cursor this server did not issue.
var ErrInvalidCursor = errors.New("invalid page cursor")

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

// Job is one background job as River records it.
type Job struct {
	ID                   int64
	Kind, Queue, State   string
	Attempt, MaxAttempts int
	LastError            string
	// Args are the job's arguments as JSON.
	Args                     string
	CreatedAt, ScheduledAt   time.Time
	AttemptedAt, FinalizedAt *time.Time
}

// Finished reports whether the job will not run again unless retried.
func (j Job) Finished() bool {
	return j.State == JobStateCompleted || j.State == JobStateCancelled || j.State == JobStateDiscarded
}

// River job states.
const (
	JobStateAvailable = "available"
	JobStateScheduled = "scheduled"
	JobStatePending   = "pending"
	JobStateRunning   = "running"
	JobStateRetryable = "retryable"
	JobStateCompleted = "completed"
	JobStateCancelled = "cancelled"
	JobStateDiscarded = "discarded"
)

// JobStates are every state a job can be listed by.
var JobStates = []string{
	JobStateAvailable, JobStateScheduled, JobStatePending, JobStateRunning,
	JobStateRetryable, JobStateCompleted, JobStateCancelled, JobStateDiscarded,
}

type JobsFilter struct {
	Kind, State string
	// Cursor continues a previous page; empty starts from the newest job.
	Cursor string
	Limit  int
}

type JobsPage struct {
	Jobs       []Job
	NextCursor string
	Queues     []JobQueue
	SyncPaused bool
}

type JobQueue struct {
	Name   string
	Paused bool
}

// CronJob is a scheduled job: a cron expression, or a step of the nightly
// analysis, with its latest job.
type CronJob struct {
	JobName, Schedule string
	Enabled           bool
	NextRunAt         *time.Time
	LastRun           *Job
}
