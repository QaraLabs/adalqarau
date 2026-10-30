package owsjournalshadow

import (
	"context"
	"testing"
	"time"
)

type stubClient struct {
	events []Event
	stats  FetchStats
}

func (client stubClient) Fetch(context.Context, time.Time, time.Time, int) ([]Event, FetchStats, error) {
	return client.events, client.stats, nil
}

type stubContracts struct {
	states map[int64]ContractState
	asked  []int64
}

func (contracts *stubContracts) ContractStates(_ context.Context, ids []int64) (map[int64]ContractState, error) {
	contracts.asked = ids
	return contracts.states, nil
}

type stubRepository struct {
	saved Summary
}

func (repository *stubRepository) Save(_ context.Context, summary Summary) error {
	repository.saved = summary
	return nil
}

func (*stubRepository) DeleteExpired(context.Context, int) (int64, error) { return 0, nil }

func TestCompareDayKeepsLatestValidContractEvent(t *testing.T) {
	t.Parallel()
	location, err := time.LoadLocation("Asia/Almaty")
	if err != nil {
		t.Fatal(err)
	}
	repository := &stubRepository{}
	contracts := &stubContracts{states: map[int64]ContractState{10: {}}}
	service := New(stubClient{
		events: []Event{
			{ObjectID: "10", Action: "U", ActionDate: "2026-09-02 10:00:00", Service: "contract"},
			{ObjectID: "10", Action: "D", ActionDate: "2026-09-02 11:00:00", Service: "contract"},
			{ObjectID: "bad", Action: "U", ActionDate: "2026-09-02 11:00:00", Service: "contract"},
			{ObjectID: "20", Action: "X", ActionDate: "2026-09-02 11:00:00", Service: "contract"},
			{ObjectID: "30", Action: "U", ActionDate: "2026-09-02 11:00:00", Service: "subject"},
		},
		stats: FetchStats{Pages: 1, Events: 5},
	}, contracts, repository, location)

	summary, err := service.CompareDay(context.Background(), time.Date(2026, 9, 2, 12, 0, 0, 0, location), 10, 14)
	if err != nil {
		t.Fatal(err)
	}
	if len(contracts.asked) != 1 || contracts.asked[0] != 10 {
		t.Fatalf("compared contracts = %v", contracts.asked)
	}
	if summary.ContractEvents != 4 || summary.InvalidContractEvents != 2 || summary.UnreconciledDeletions != 1 || repository.saved.ObservedDate.Hour() != 0 {
		t.Fatalf("summary = %+v", summary)
	}
}

func TestCompareClassifiesEventsAgainstStoredContracts(t *testing.T) {
	t.Parallel()
	at := time.Date(2026, 9, 2, 10, 0, 0, 0, time.UTC)
	result := compare(map[int64]latestEvent{
		1: {at: at},
		2: {at: at},
		3: {at: at},
		4: {at: at},
		5: {at: at, deleted: true},
		6: {at: at, deleted: true},
	}, map[int64]ContractState{
		1: {LastUpdateDate: at},
		2: {LastUpdateDate: at.Add(-time.Hour)},
		3: {LastUpdateDate: at, Deleted: true},
		5: {LastUpdateDate: at},
		6: {LastUpdateDate: at, Deleted: true},
	})
	want := Comparison{
		UpdatedContracts: 4, DeletedContracts: 2, CurrentContracts: 1,
		StaleContracts: 2, MissingContracts: 1, UnreconciledDeletions: 1,
	}
	if result != want {
		t.Fatalf("comparison = %+v", result)
	}
}
