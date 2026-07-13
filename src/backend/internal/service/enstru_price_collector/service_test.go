package enstrupricecollector

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	model "github.com/QaraLabs/adalqarau/src/backend/internal/model/enstru_price_data"
)

type fakePriceDataRepository struct {
	existingYears []int
	savedReports  []*model.PriceReport
}

func (r *fakePriceDataRepository) GetDistinctEnstruCodes(
	context.Context,
	int,
	int,
) ([]model.EnstruWithUnit, error) {
	return nil, nil
}

func (r *fakePriceDataRepository) GetExistingYears(context.Context, string, string) ([]int, error) {
	return r.existingYears, nil
}

func (r *fakePriceDataRepository) SavePriceReport(
	_ context.Context,
	report *model.PriceReport,
) error {
	r.savedReports = append(r.savedReports, report)
	return nil
}

type fakePriceReportClient struct {
	fetch func(ctx context.Context, enstru, unitCode, unitName string, year int) (*model.PriceReport, error)
}

func (c *fakePriceReportClient) FetchPriceReport(
	ctx context.Context,
	enstru, unitCode, unitName string,
	year int,
) (*model.PriceReport, error) {
	return c.fetch(ctx, enstru, unitCode, unitName, year)
}

func TestCollectForSingleEnstruReturnsFailuresAfterContinuingOtherYears(t *testing.T) {
	t.Parallel()

	existingYears := make([]int, 0, time.Now().Year()-minYear-1)
	for year := minYear + 2; year <= time.Now().Year(); year++ {
		existingYears = append(existingYears, year)
	}

	repo := &fakePriceDataRepository{existingYears: existingYears}
	var fetchedYears []int
	client := &fakePriceReportClient{fetch: func(
		_ context.Context,
		enstru, _ string, unitName string,
		year int,
	) (*model.PriceReport, error) {
		fetchedYears = append(fetchedYears, year)
		if year == minYear {
			return nil, errors.New("upstream unavailable")
		}
		return &model.PriceReport{
			Year:    year,
			Enstru:  enstru,
			Unit:    unitName,
			Records: []model.PriceRecord{{KtruCode: enstru}},
		}, nil
	}}

	svc := NewService(repo, client)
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
	if len(repo.savedReports) != 1 {
		t.Fatalf("saved reports = %d, want 1", len(repo.savedReports))
	}
	if got := repo.savedReports[0].UnitCode; got != "796" {
		t.Fatalf("saved report unit code = %q, want %q", got, "796")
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
	) (*model.PriceReport, error) {
		calls++
		cancel()
		return nil, context.Canceled
	}}

	svc := NewService(&fakePriceDataRepository{}, client)
	err := svc.CollectForSingleEnstru(ctx, "123", "796")

	if !errors.Is(err, context.Canceled) {
		t.Fatalf("CollectForSingleEnstru() error = %v, want context.Canceled", err)
	}
	if calls != 1 {
		t.Fatalf("fetch calls = %d, want 1", calls)
	}
}
