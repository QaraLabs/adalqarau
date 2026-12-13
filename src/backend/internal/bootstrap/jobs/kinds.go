package jobs

import (
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/internal/exports"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/rivertype"
)

// Queues are the concurrency lanes. A job never waits behind another lane.
const (
	// QueueAnalysis runs the nightly analytics build.
	QueueAnalysis = "analysis"
	// QueueIngest holds jobs that wait on the procurement source, apart from
	// contract synchronization.
	QueueIngest = "ingest"
	// QueueMaintenance holds short housekeeping and monitoring jobs.
	QueueMaintenance = "maintenance"
	// QueueSync synchronizes contracts. Pausing it and QueueSyncTenders
	// pauses contract synchronization.
	QueueSync = "sync"
	// QueueSyncTenders fetches the participants of the tenders contract
	// synchronization observes. They are many short jobs that must not wait
	// behind a long contract window.
	QueueSyncTenders = "sync_tenders"
	// QueueExport generates Excel exports and tells their authors about them.
	QueueExport = "export"
)

// SyncQueues are the queues paused together when contract synchronization is
// paused.
var SyncQueues = []string{QueueSync, QueueSyncTenders}

// Kinds of the scheduled jobs. A scheduled job has a cron expression in
// config.yaml, or is a step of the nightly analysis.
const (
	KindNightlyAnalysis         = "nightly_analysis"
	KindBuildAnalytics          = "build_analytics"
	KindCollectEnstruPrices     = "collect_enstru_prices"
	KindMonitorOperations       = "monitor_operations"
	KindCleanupExpiredCache     = "cleanup_expired_cache"
	KindCleanupExpiredExports   = "cleanup_expired_exports"
	KindSyncContracts           = "sync_contracts"
	KindSyncActiveTenders       = "sync_active_tenders"
	KindSyncRNURegistry         = "sync_rnu_registry"
	KindCompareOWSJournalShadow = "compare_ows_journal_shadow"
)

// Kinds of the jobs other jobs and requests create.
const (
	KindSyncArchivalContracts  = "sync_archival_contracts"
	KindSyncTenderParticipants = "sync_tender_participants"
	KindExportUnload           = "export_unload"
	KindNotifyUnloadCreated    = "notify_unload_created"
	KindNotifyUnloadFailed     = "notify_unload_failed"
)

// activeStates are the states in which a job still has work to do. A job
// unique among them runs one at a time; once it finishes, the next one may be
// inserted. River requires pending, scheduled, available, and running.
var activeStates = []rivertype.JobState{
	rivertype.JobStateAvailable,
	rivertype.JobStatePending,
	rivertype.JobStateRetryable,
	rivertype.JobStateRunning,
	rivertype.JobStateScheduled,
}

// ScheduledArgs are the arguments every scheduled job carries: the occurrence
// it runs for. Everything a job derives from "now" is derived from it, so all
// attempts of one occurrence agree.
type ScheduledArgs struct {
	Occurrence time.Time `json:"occurrence"`
}

func (a ScheduledArgs) occurrence() time.Time { return a.Occurrence }

// scheduledInsertOpts keeps one occurrence of a scheduled job at a time: an
// occurrence that comes due while another is waiting or running is skipped.
func scheduledInsertOpts(queue string, maxAttempts int) *river.InsertOpts {
	return &river.InsertOpts{
		Queue:       queue,
		MaxAttempts: max(maxAttempts, 1),
		UniqueOpts:  river.UniqueOpts{ByState: activeStates},
	}
}

type NightlyAnalysisArgs struct{ ScheduledArgs }

func (NightlyAnalysisArgs) Kind() string { return KindNightlyAnalysis }

// BuildAnalyticsArgs computes and publishes the analytics build of an
// occurrence.
type BuildAnalyticsArgs struct {
	ScheduledArgs
	// Nightly is set when nightly_analysis inserted the build. A nightly
	// build is skipped when nothing it reads changed; one an administrator
	// asked for always runs.
	Nightly bool `json:"nightly,omitempty"`
}

func (BuildAnalyticsArgs) Kind() string { return KindBuildAnalytics }

type CollectEnstruPricesArgs struct{ ScheduledArgs }

func (CollectEnstruPricesArgs) Kind() string { return KindCollectEnstruPrices }

type MonitorOperationsArgs struct{ ScheduledArgs }

func (MonitorOperationsArgs) Kind() string { return KindMonitorOperations }

type CleanupExpiredCacheArgs struct{ ScheduledArgs }

func (CleanupExpiredCacheArgs) Kind() string { return KindCleanupExpiredCache }

type CleanupExpiredExportsArgs struct{ ScheduledArgs }

func (CleanupExpiredExportsArgs) Kind() string { return KindCleanupExpiredExports }

type SyncContractsArgs struct{ ScheduledArgs }

func (SyncContractsArgs) Kind() string { return KindSyncContracts }

type SyncActiveTendersArgs struct{ ScheduledArgs }

func (SyncActiveTendersArgs) Kind() string { return KindSyncActiveTenders }

type SyncRNURegistryArgs struct{ ScheduledArgs }

func (SyncRNURegistryArgs) Kind() string { return KindSyncRNURegistry }

type CompareOWSJournalShadowArgs struct{ ScheduledArgs }

func (CompareOWSJournalShadowArgs) Kind() string { return KindCompareOWSJournalShadow }

// SyncArchivalContractsArgs backfills the contracts of one financial year.
// Its progress is kept in archival_contract_sync_progress, so a year that is
// complete is never fetched again.
type SyncArchivalContractsArgs struct {
	FinYear int `json:"fin_year"`
}

func (SyncArchivalContractsArgs) Kind() string { return KindSyncArchivalContracts }

func (SyncArchivalContractsArgs) InsertOpts() river.InsertOpts {
	return river.InsertOpts{
		Queue: QueueSync,
		// The incremental window is fresher data and goes first.
		Priority:    3,
		MaxAttempts: 3,
		// A year that failed its last attempt is not inserted again every
		// window while its job is retained; an administrator retries it.
		UniqueOpts: river.UniqueOpts{ByArgs: true, ByState: append(
			[]rivertype.JobState{rivertype.JobStateCancelled, rivertype.JobStateDiscarded}, activeStates...)},
	}
}

// SyncTenderParticipantsArgs fetches the participants of one tender as of
// the source update that made it observed. A tender observed again with the
// same update is skipped while the completed job is retained, which covers the
// days the incremental window overlaps.
type SyncTenderParticipantsArgs struct {
	TrdBuyID int64 `json:"trd_buy_id"`
	// SourceUpdatedAt is the contract update that observed the tender. It is
	// nil for archival pages, which carry no update time.
	SourceUpdatedAt *time.Time `json:"source_updated_at,omitempty"`
}

func (SyncTenderParticipantsArgs) Kind() string { return KindSyncTenderParticipants }

func (SyncTenderParticipantsArgs) InsertOpts() river.InsertOpts {
	return river.InsertOpts{
		Queue:       QueueSyncTenders,
		MaxAttempts: 3,
		UniqueOpts:  river.UniqueOpts{ByArgs: true},
	}
}

// ExportUnloadArgs generates the Excel file of one unload request.
type ExportUnloadArgs struct {
	UnloadID int64 `json:"unload_id"`
}

func (ExportUnloadArgs) Kind() string { return KindExportUnload }

func (ExportUnloadArgs) InsertOpts() river.InsertOpts {
	return river.InsertOpts{
		Queue:       QueueExport,
		MaxAttempts: exports.UnloadMaxAttempts,
		UniqueOpts:  river.UniqueOpts{ByArgs: true},
	}
}

// NotifyUnloadCreatedArgs tells the export channel about a new unload request.
type NotifyUnloadCreatedArgs struct {
	UnloadID int64 `json:"unload_id"`
}

func (NotifyUnloadCreatedArgs) Kind() string { return KindNotifyUnloadCreated }

func (NotifyUnloadCreatedArgs) InsertOpts() river.InsertOpts {
	return river.InsertOpts{
		// Run notifications on QueueMaintenance so long Excel exports in
		// QueueExport never delay export-created alerts.
		Queue:       QueueMaintenance,
		MaxAttempts: exports.NotificationMaxAttempts,
		UniqueOpts:  river.UniqueOpts{ByArgs: true},
	}
}

// NotifyUnloadFailedArgs tells the author that their unload request failed.
type NotifyUnloadFailedArgs struct {
	UnloadID int64 `json:"unload_id"`
}

func (NotifyUnloadFailedArgs) Kind() string { return KindNotifyUnloadFailed }

func (NotifyUnloadFailedArgs) InsertOpts() river.InsertOpts {
	return river.InsertOpts{
		Queue:       QueueMaintenance,
		MaxAttempts: exports.NotificationMaxAttempts,
		UniqueOpts:  river.UniqueOpts{ByArgs: true},
	}
}
