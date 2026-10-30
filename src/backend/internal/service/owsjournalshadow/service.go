package owsjournalshadow

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"
)

const contractServiceName = "contract"

type Event struct {
	ObjectID   string `json:"object_id"`
	Action     string `json:"action"`
	ActionDate string `json:"date_action"`
	Service    string `json:"service_name"`
}

type FetchStats struct {
	Pages            int
	Events           int64
	NetworkRetries   int
	TimeoutRetries   int
	RateLimitRetries int
	ServerRetries    int
	DecodeRetries    int
}

type Client interface {
	Fetch(context.Context, time.Time, time.Time, int) ([]Event, FetchStats, error)
}

type Comparison struct {
	UpdatedContracts      int64
	DeletedContracts      int64
	CurrentContracts      int64
	StaleContracts        int64
	MissingContracts      int64
	UnreconciledDeletions int64
}

type Summary struct {
	ObservedDate          time.Time
	ContractEvents        int64
	InvalidContractEvents int64
	Comparison
	FetchStats
}

type Repository interface {
	Save(context.Context, Summary) error
	DeleteExpired(context.Context, int) (int64, error)
}

// ContractState is what the fact store holds about a contract.
type ContractState struct {
	LastUpdateDate time.Time
	Deleted        bool
}

// Contracts reads the stored state of contracts. A contract it does not hold
// is absent from the result. States are as of the published build, so an
// event newer than the build counts as stale until the next one.
type Contracts interface {
	ContractStates(context.Context, []int64) (map[int64]ContractState, error)
}

type Service struct {
	client     Client
	contracts  Contracts
	repository Repository
	location   *time.Location
}

func New(client Client, contracts Contracts, repository Repository, location *time.Location) *Service {
	return &Service{client: client, contracts: contracts, repository: repository, location: location}
}

func (s *Service) CompareDay(ctx context.Context, day time.Time, maxPages, retentionDays int) (Summary, error) {
	if maxPages <= 0 || retentionDays < 7 || retentionDays > 14 {
		return Summary{}, fmt.Errorf("invalid journal shadow bounds")
	}
	day = time.Date(day.Year(), day.Month(), day.Day(), 0, 0, 0, 0, s.location)
	events, stats, err := s.client.Fetch(ctx, day, day, maxPages)
	if err != nil {
		return Summary{ObservedDate: day, FetchStats: stats}, fmt.Errorf("fetch OWS journal: %w", err)
	}

	latest := make(map[int64]latestEvent)
	var contractEvents, invalidIDs int64
	for _, event := range events {
		if !strings.EqualFold(event.Service, contractServiceName) {
			continue
		}
		contractEvents++
		id, parseErr := strconv.ParseInt(event.ObjectID, 10, 64)
		at, dateErr := parseActionTime(event.ActionDate, s.location)
		validAction := strings.EqualFold(event.Action, "U") || strings.EqualFold(event.Action, "D")
		if parseErr != nil || id <= 0 || dateErr != nil || !validAction {
			invalidIDs++
			continue
		}
		deleted := strings.EqualFold(event.Action, "D")
		if current, ok := latest[id]; !ok || at.After(current.at) || (at.Equal(current.at) && deleted) {
			latest[id] = latestEvent{at: at, deleted: deleted}
		}
	}

	ids := make([]int64, 0, len(latest))
	for id := range latest {
		ids = append(ids, id)
	}
	states, err := s.contracts.ContractStates(ctx, ids)
	if err != nil {
		return Summary{}, fmt.Errorf("compare journal contracts: %w", err)
	}
	summary := Summary{
		ObservedDate:          day,
		ContractEvents:        contractEvents,
		InvalidContractEvents: invalidIDs,
		Comparison:            compare(latest, states),
		FetchStats:            stats,
	}
	if err = s.repository.Save(ctx, summary); err != nil {
		return Summary{}, fmt.Errorf("save journal shadow summary: %w", err)
	}
	if _, err = s.repository.DeleteExpired(ctx, retentionDays); err != nil {
		return Summary{}, fmt.Errorf("delete expired journal shadow summaries: %w", err)
	}
	return summary, nil
}

type latestEvent struct {
	at      time.Time
	deleted bool
}

// compare classifies each contract's latest event against its stored state.
func compare(latest map[int64]latestEvent, states map[int64]ContractState) Comparison {
	var result Comparison
	for id, event := range latest {
		state, stored := states[id]
		switch {
		case event.deleted:
			result.DeletedContracts++
			if stored && !state.Deleted {
				result.UnreconciledDeletions++
			}
		case !stored:
			result.UpdatedContracts++
			result.MissingContracts++
		case !state.Deleted && !state.LastUpdateDate.Before(event.at):
			result.UpdatedContracts++
			result.CurrentContracts++
		default:
			result.UpdatedContracts++
			result.StaleContracts++
		}
	}
	return result
}

func parseActionTime(value string, location *time.Location) (time.Time, error) {
	if parsed, err := time.Parse(time.RFC3339, value); err == nil {
		return parsed, nil
	}
	return time.ParseInLocation("2006-01-02 15:04:05", value, location)
}
