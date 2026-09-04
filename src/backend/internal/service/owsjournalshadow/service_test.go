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

type stubRepository struct {
	events map[int64]struct {
		at      time.Time
		deleted bool
	}
	saved Summary
}

func (repository *stubRepository) Compare(_ context.Context, ids []int64, times []time.Time, deleted []bool) (Comparison, error) {
	repository.events = make(map[int64]struct {
		at      time.Time
		deleted bool
	}, len(ids))
	for index, id := range ids {
		repository.events[id] = struct {
			at      time.Time
			deleted bool
		}{times[index], deleted[index]}
	}
	return Comparison{CurrentContracts: 1, UnreconciledDeletions: 1}, nil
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
	service := New(stubClient{
		events: []Event{
			{ObjectID: "10", Action: "U", ActionDate: "2026-09-02 10:00:00", Service: "contract"},
			{ObjectID: "10", Action: "D", ActionDate: "2026-09-02 11:00:00", Service: "contract"},
			{ObjectID: "bad", Action: "U", ActionDate: "2026-09-02 11:00:00", Service: "contract"},
			{ObjectID: "20", Action: "X", ActionDate: "2026-09-02 11:00:00", Service: "contract"},
			{ObjectID: "30", Action: "U", ActionDate: "2026-09-02 11:00:00", Service: "subject"},
		},
		stats: FetchStats{Pages: 1, Events: 5},
	}, repository, location)

	summary, err := service.CompareDay(context.Background(), time.Date(2026, 9, 2, 12, 0, 0, 0, location), 10, 14)
	if err != nil {
		t.Fatal(err)
	}
	if len(repository.events) != 1 || !repository.events[10].deleted {
		t.Fatalf("compared events = %+v", repository.events)
	}
	if summary.ContractEvents != 4 || summary.InvalidContractEvents != 2 || summary.CurrentContracts != 1 || repository.saved.ObservedDate.Hour() != 0 {
		t.Fatalf("summary = %+v", summary)
	}
}
