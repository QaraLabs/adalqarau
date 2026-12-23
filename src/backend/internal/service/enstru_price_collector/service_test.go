package enstrupricecollector

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"testing"
	"time"

	enstrupricedata "github.com/QaraLabs/adalqarau/src/backend/internal/model/enstru_price_data"
)

// fakeReferencePrices records the prices it is sent and how many marks had
// been made at that moment.
type fakeReferencePrices struct {
	existingYears []int
	saved         []enstrupricedata.EnstruPriceData
	marksBefore   []int
	marks         int
	err           error
}

func (r *fakeReferencePrices) ExistingYears(context.Context, string, string) ([]int, error) {
	return r.existingYears, nil
}

func (r *fakeReferencePrices) IngestReferencePrices(_ context.Context, prices []enstrupricedata.EnstruPriceData) error {
	r.marksBefore = append(r.marksBefore, r.marks)
	if r.err != nil {
		return r.err
	}
	r.saved = append(r.saved, prices...)
	return nil
}

func (r *fakeReferencePrices) BumpIngestionGeneration(context.Context) error {
	r.marks++
	return nil
}

// allYearsExcept returns every collected year but the given one, so a test
// fetches exactly that year.
func allYearsExcept(missing int) []int {
	var years []int
	for year := minYear; year <= time.Now().Year(); year++ {
		if year != missing {
			years = append(years, year)
		}
	}
	return years
}

// reportClient answers every request with a report of the given average
// contract prices; nil is a record without a price.
func reportClient(prices ...*float64) *fakePriceReportClient {
	return &fakePriceReportClient{fetch: func(
		_ context.Context,
		enstru, _, unitName string,
		year int,
	) (*enstrupricedata.PriceReport, error) {
		report := &enstrupricedata.PriceReport{Year: year, Enstru: enstru, Unit: unitName}
		for _, price := range prices {
			report.Records = append(report.Records, enstrupricedata.PriceRecord{KtruCode: enstru, AvgPriceContract: price})
		}
		return report, nil
	}}
}

type fakePriceReportClient struct {
	fetch func(ctx context.Context, enstru, unitCode, unitName string, year int) (*enstrupricedata.PriceReport, error)
}

func (c *fakePriceReportClient) FetchPriceReport(
	ctx context.Context,
	enstru, unitCode, unitName string,
	year int,
) (*enstrupricedata.PriceReport, error) {
	return c.fetch(ctx, enstru, unitCode, unitName, year)
}

func TestCollectForSingleEnstruReturnsFailuresAfterContinuingOtherYears(t *testing.T) {
	t.Parallel()

	existingYears := make([]int, 0, time.Now().Year()-minYear-1)
	for year := minYear + 2; year <= time.Now().Year(); year++ {
		existingYears = append(existingYears, year)
	}

	repo := &fakeReferencePrices{existingYears: existingYears}
	var fetchedYears []int
	client := &fakePriceReportClient{fetch: func(
		_ context.Context,
		enstru, _ string, unitName string,
		year int,
	) (*enstrupricedata.PriceReport, error) {
		fetchedYears = append(fetchedYears, year)
		if year == minYear {
			return nil, errors.New("upstream unavailable")
		}
		return &enstrupricedata.PriceReport{
			Year:    year,
			Enstru:  enstru,
			Unit:    unitName,
			Records: []enstrupricedata.PriceRecord{{KtruCode: enstru}},
		}, nil
	}}

	svc := NewService(slog.New(slog.DiscardHandler), repo, client, repo)
	err := svc.CollectForSingleEnstru(context.Background(), "123", "796")

	if err == nil {
		t.Fatal("CollectForSingleEnstru() error = nil, want year failure")
	}
	if !strings.Contains(err.Error(), fmt.Sprintf("year %d", minYear)) ||
		!strings.Contains(err.Error(), "upstream unavailable") {
		t.Fatalf("CollectForSingleEnstru() error = %q, want year and upstream error", err)
	}
	if got, want := fmt.Sprint(fetchedYears), fmt.Sprint([]int{minYear, minYear + 1}); got != want {
		t.Fatalf("fetched years = %s, want %s", got, want)
	}
	if len(repo.saved) != 1 {
		t.Fatalf("saved prices = %d, want 1", len(repo.saved))
	}
	if got := repo.saved[0].RefUnitsCode; got != "796" {
		t.Fatalf("saved unit code = %q, want %q", got, "796")
	}
}

func TestCollectSavesTheRecordCountAndTheMedianContractPrice(t *testing.T) {
	t.Parallel()

	repo := &fakeReferencePrices{existingYears: allYearsExcept(2020)}
	low, high, zero := 100.0, 200.0, 0.0
	// Records without a positive price are counted but do not move the median.
	svc := NewService(slog.New(slog.DiscardHandler), repo, reportClient(&high, nil, &low, &zero), repo)

	if err := svc.CollectForSingleEnstru(context.Background(), "123", "796"); err != nil {
		t.Fatalf("CollectForSingleEnstru() error = %v", err)
	}
	if len(repo.saved) != 1 {
		t.Fatalf("saved prices = %d, want 1", len(repo.saved))
	}
	saved := repo.saved[0]
	if saved.RefEnstruCode != "123" || saved.RefUnitsCode != "796" || saved.Year != 2020 {
		t.Fatalf("saved price is for %s/%s/%d, want 123/796/2020", saved.RefEnstruCode, saved.RefUnitsCode, saved.Year)
	}
	if saved.MedianPrice == nil || *saved.MedianPrice != 150 {
		t.Fatalf("saved median = %v, want 150", saved.MedianPrice)
	}
	if saved.RecordCount != 4 {
		t.Fatalf("saved record count = %d, want 4", saved.RecordCount)
	}
}

func TestCollectMarksIngestionAroundEachPrice(t *testing.T) {
	t.Parallel()

	repo := &fakeReferencePrices{existingYears: allYearsExcept(2020)}
	price := 100.0
	svc := NewService(slog.New(slog.DiscardHandler), repo, reportClient(&price), repo)

	if err := svc.CollectForSingleEnstru(context.Background(), "123", "796"); err != nil {
		t.Fatalf("CollectForSingleEnstru() error = %v", err)
	}
	if fmt.Sprint(repo.marksBefore) != "[1]" || repo.marks != 2 {
		t.Fatalf("marks before ingesting = %v, total %d: want one before and one after", repo.marksBefore, repo.marks)
	}
}

func TestCollectReportsARejectedPrice(t *testing.T) {
	t.Parallel()

	repo := &fakeReferencePrices{existingYears: allYearsExcept(2020), err: errors.New("analytics unavailable")}
	price := 100.0
	svc := NewService(slog.New(slog.DiscardHandler), repo, reportClient(&price), repo)

	err := svc.CollectForSingleEnstru(context.Background(), "123", "796")
	if err == nil || !strings.Contains(err.Error(), "analytics unavailable") {
		t.Fatalf("CollectForSingleEnstru() error = %v, want the store failure", err)
	}
}

func TestCollectForSingleEnstruStopsAfterContextCancellation(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithCancel(context.Background())
	calls := 0
	client := &fakePriceReportClient{fetch: func(
		_ context.Context,
		_, _, _ string,
		_ int,
	) (*enstrupricedata.PriceReport, error) {
		calls++
		cancel()
		return nil, context.Canceled
	}}

	repo := &fakeReferencePrices{}
	svc := NewService(slog.New(slog.DiscardHandler), repo, client, repo)
	err := svc.CollectForSingleEnstru(ctx, "123", "796")

	if !errors.Is(err, context.Canceled) {
		t.Fatalf("CollectForSingleEnstru() error = %v, want context.Canceled", err)
	}
	if calls != 1 {
		t.Fatalf("fetch calls = %d, want 1", calls)
	}
}

// A year that is collected while it runs holds only the purchases made so far,
// so having the year stored is no reason to leave it.
func TestRefreshCollectsAgainFromTheYearOfTheLastCollection(t *testing.T) {
	t.Parallel()

	thisYear := time.Now().Year()
	for _, tc := range []struct {
		name          string
		collectedYear int
		want          []int
	}{
		{"collected this year", thisYear, []int{thisYear}},
		{"collected last year, which has ended since", thisYear - 1, []int{thisYear - 1, thisYear}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			repo := &fakeReferencePrices{existingYears: allYearsExcept(0)}
			price := 100.0
			svc := NewService(slog.New(slog.DiscardHandler), repo, reportClient(&price), repo)
			collectedAt := time.Date(tc.collectedYear, time.June, 1, 0, 0, 0, 0, time.Local)
			if err := svc.Refresh(t.Context(), "123", "796", collectedAt); err != nil {
				t.Fatalf("Refresh() error = %v", err)
			}

			var years []int
			for _, saved := range repo.saved {
				years = append(years, saved.Year)
			}
			if fmt.Sprint(years) != fmt.Sprint(tc.want) {
				t.Fatalf("saved years = %v, want %v", years, tc.want)
			}
		})
	}
}
