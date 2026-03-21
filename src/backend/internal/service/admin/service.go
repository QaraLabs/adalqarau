package admin

import (
	"context"
	"errors"
	"time"

	adminrepo "github.com/DACA-Project/daca/src/backend/internal/repository/admin"
)

//go:generate minimock -i Repository -o ./mocks -s "_mock.go"

// Repository defines the interface for admin data access.
type Repository interface {
	GetTableStats(ctx context.Context) ([]adminrepo.TableStats, error)
	GetJobsState(ctx context.Context, jobNames []string) (map[string]adminrepo.JobState, error)
	HasRunningJob(ctx context.Context, jobName string) (bool, error)
	GetRecentUserActions(
		ctx context.Context,
		filter adminrepo.UserActionsFilter,
	) ([]adminrepo.UserAction, int64, error)
	GetUnloads(ctx context.Context, filter adminrepo.UnloadsFilter) ([]adminrepo.Unload, error)
	CountUnloads(ctx context.Context, filter adminrepo.UnloadsFilter) (int64, error)
	GetCompanyReports(
		ctx context.Context,
		filter adminrepo.CompanyReportsFilter,
	) ([]adminrepo.CompanyReport, error)
	CountCompanyReports(ctx context.Context, filter adminrepo.CompanyReportsFilter) (int64, error)
	GetCompanyReportByID(ctx context.Context, reportID int64) (*adminrepo.CompanyReport, error)
	DeleteCompanyReportByID(ctx context.Context, reportID int64) error
	GetUnloadByID(ctx context.Context, unloadID int64) (*adminrepo.Unload, error)
	DeleteUnloadByID(ctx context.Context, unloadID int64) error
	ListUnloadURLs(ctx context.Context) ([]string, error)
	ListCompanyReportStorageObjects(ctx context.Context) ([]adminrepo.StorageObject, error)
	TruncateExportsTables(ctx context.Context) error
}

// RefreshRunner executes refresh jobs on demand.
type RefreshRunner interface {
	TriggerRefresh(ctx context.Context, target RefreshTarget) error
}

type ReportStorage interface {
	DeleteFile(ctx context.Context, bucket, key string) error
	GetBucket() string
}

type Service struct {
	repo          Repository
	reportStorage ReportStorage
	refreshRunner RefreshRunner
}

func NewService(repo Repository, reportStorage ...ReportStorage) *Service {
	var storage ReportStorage
	if len(reportStorage) > 0 {
		storage = reportStorage[0]
	}

	return &Service{
		repo:          repo,
		reportStorage: storage,
	}
}

// WithRefreshRunner configures manual refresh runner dependency.
func (s *Service) WithRefreshRunner(refreshRunner RefreshRunner) *Service {
	s.refreshRunner = refreshRunner
	return s
}

// RefreshTarget identifies a refreshable dataset.
type RefreshTarget string

const (
	RefreshTargetContractSumIncrease   RefreshTarget = "contract_sum_increase"
	RefreshTargetContractFragmentation RefreshTarget = "contract_fragmentation"
	RefreshTargetPartnershipIntensity  RefreshTarget = "partnership_intensity"
	RefreshTargetAcceleratedPayments   RefreshTarget = "accelerated_payments"
	RefreshTargetSuperDumping          RefreshTarget = "super_dumping"
	RefreshTargetMinimalDumping        RefreshTarget = "minimal_dumping"
	RefreshTargetJointBidders          RefreshTarget = "joint_bidders"
	RefreshTargetAnomalousPrices       RefreshTarget = "anomalous_prices"
	RefreshTargetVisualization         RefreshTarget = "visualization"
	RefreshTargetSuspiciousContracts   RefreshTarget = "suspicious_contracts"
)

// RefreshState is current status of a refresh target.
type RefreshState string

const (
	RefreshStateRunning   RefreshState = "running"
	RefreshStateCompleted RefreshState = "completed"
	RefreshStateFailed    RefreshState = "failed"
	RefreshStateIdle      RefreshState = "idle"
)

// RefreshStatus describes refresh status for a single target.
type RefreshStatus struct {
	Target      RefreshTarget
	State       RefreshState
	LastUpdated *time.Time
	StartedAt   *time.Time
}

var ErrUnsupportedRefreshTarget = errors.New("unsupported refresh target")

func errRefreshRunnerNotConfigured() error {
	return errors.New("refresh runner is not configured")
}

func orderedRefreshTargets() []RefreshTarget {
	return []RefreshTarget{
		RefreshTargetContractSumIncrease,
		RefreshTargetContractFragmentation,
		RefreshTargetPartnershipIntensity,
		RefreshTargetAcceleratedPayments,
		RefreshTargetSuperDumping,
		RefreshTargetMinimalDumping,
		RefreshTargetJointBidders,
		RefreshTargetAnomalousPrices,
		RefreshTargetVisualization,
		RefreshTargetSuspiciousContracts,
	}
}

func targetJobName(target RefreshTarget) (string, bool) {
	switch target {
	case RefreshTargetContractSumIncrease:
		return "process_contract_diff", true
	case RefreshTargetContractFragmentation:
		return "process_contract_fragmentation", true
	case RefreshTargetPartnershipIntensity:
		return "process_pairs", true
	case RefreshTargetAcceleratedPayments:
		return "process_problematic_contracts", true
	case RefreshTargetSuperDumping:
		return "process_dumping_contracts", true
	case RefreshTargetMinimalDumping:
		return "process_minimal_dumping_contracts", true
	case RefreshTargetJointBidders:
		return "process_frequent_cobidders", true
	case RefreshTargetAnomalousPrices:
		return "process_anomalous_prices", true
	case RefreshTargetVisualization:
		return "process_analytics", true
	case RefreshTargetSuspiciousContracts:
		return "process_suspicious_contracts", true
	default:
		return "", false
	}
}

// TriggerRefresh starts manual refresh for selected target.
func (s *Service) TriggerRefresh(ctx context.Context, target RefreshTarget) error {
	if _, ok := targetJobName(target); !ok {
		return ErrUnsupportedRefreshTarget
	}
	if s.refreshRunner == nil {
		return errRefreshRunnerNotConfigured()
	}
	return s.refreshRunner.TriggerRefresh(ctx, target)
}

// GetRefreshStatuses returns status list for all refresh targets.
func (s *Service) GetRefreshStatuses(ctx context.Context) ([]RefreshStatus, error) {
	targets := orderedRefreshTargets()
	jobNames := make([]string, 0, len(targets))
	for _, target := range targets {
		jobName, _ := targetJobName(target)
		jobNames = append(jobNames, jobName)
	}

	jobsState, err := s.repo.GetJobsState(ctx, jobNames)
	if err != nil {
		return nil, err
	}

	statuses := make([]RefreshStatus, 0, len(targets))
	for _, target := range targets {
		jobName, _ := targetJobName(target)
		jobState := jobsState[jobName]

		state := RefreshStateIdle
		switch {
		case jobState.IsRunning:
			state = RefreshStateRunning
		case jobState.LastStatus == "failed" || jobState.LastStatus == "timeout":
			state = RefreshStateFailed
		case jobState.LastCompletedAt != nil:
			state = RefreshStateCompleted
		}

		statuses = append(statuses, RefreshStatus{
			Target:      target,
			State:       state,
			LastUpdated: jobState.LastCompletedAt,
			StartedAt:   jobState.RunningStartedAt,
		})
	}

	return statuses, nil
}

// TableStats represents statistics for a database table.
type TableStats struct {
	Name     string
	RowCount int64
}

// GetTableStats returns row counts for all database tables.
func (s *Service) GetTableStats(ctx context.Context) ([]TableStats, error) {
	repoStats, err := s.repo.GetTableStats(ctx)
	if err != nil {
		return nil, err
	}

	stats := make([]TableStats, len(repoStats))
	for i, rs := range repoStats {
		stats[i] = TableStats{
			Name:     rs.Name,
			RowCount: rs.RowCount,
		}
	}

	return stats, nil
}
