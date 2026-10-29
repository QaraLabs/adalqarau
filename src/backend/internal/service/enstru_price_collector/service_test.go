package enstrupricecollector

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	model "github.com/QaraLabs/adalqarau/src/backend/internal/model/enstru_price_data"
)

type fakePriceDataRepository struct {
	existingYears []int
	saved         []*model.EnstruPriceData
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

func (r *fakePriceDataRepository) UpsertPriceData(
	_ context.Context,
	data *model.EnstruPriceData,
) error {
	r.saved = append(r.saved, data)
	return nil
}

// fakeMirror records the prices it is sent and what was already saved to the
// repository at that moment.
type fakeMirror struct {
	repo        *fakePriceDataRepository
	received    []model.EnstruPriceData
	savedBefore []int
	err         error
}

func (m *fakeMirror) IngestReferencePrices(_ context.Context, prices []model.EnstruPriceData) error {
	m.savedBefore = append(m.savedBefore, len(m.repo.saved))
	if m.err != nil {
		return m.err
	}
	m.received = append(m.received, prices...)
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
	) (*model.PriceReport, error) {
		report := &model.PriceReport{Year: year, Enstru: enstru, Unit: unitName}
		for _, price := range prices {
			report.Records = append(report.Records, model.PriceRecord{KtruCode: enstru, AvgPriceContract: price})
		}
		return report, nil
	}}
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
	if len(repo.saved) != 1 {
		t.Fatalf("saved prices = %d, want 1", len(repo.saved))
	}
	if got := repo.saved[0].RefUnitsCode; got != "796" {
		t.Fatalf("saved unit code = %q, want %q", got, "796")
	}
}

func TestCollectSavesEveryRecordAndTheMedianContractPrice(t *testing.T) {
	t.Parallel()

	repo := &fakePriceDataRepository{existingYears: allYearsExcept(2020)}
	low, high, zero := 100.0, 200.0, 0.0
	// Records without a positive price are stored but do not move the median.
	svc := NewService(repo, reportClient(&high, nil, &low, &zero))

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
	var records []model.PriceRecord
	if err := json.Unmarshal(saved.Data, &records); err != nil {
		t.Fatalf("saved records: %v", err)
	}
	if len(records) != 4 || records[0].AvgPriceContract == nil || *records[0].AvgPriceContract != 200 {
		t.Fatalf("saved records = %+v, want the four fetched ones in order", records)
	}
}

func TestCollectMirrorsEachPriceBeforeSavingIt(t *testing.T) {
	t.Parallel()

	repo := &fakePriceDataRepository{existingYears: allYearsExcept(2020)}
	mirror := &fakeMirror{repo: repo}
	price := 100.0
	svc := NewMirroringService(repo, reportClient(&price), mirror)

	if err := svc.CollectForSingleEnstru(context.Background(), "123", "796"); err != nil {
		t.Fatalf("CollectForSingleEnstru() error = %v", err)
	}
	if len(mirror.received) != 1 || len(repo.saved) != 1 {
		t.Fatalf("mirrored %d and saved %d prices, want 1 and 1", len(mirror.received), len(repo.saved))
	}
	if fmt.Sprint(mirror.savedBefore) != "[0]" {
		t.Fatalf("prices saved before each mirror call = %v, want [0]", mirror.savedBefore)
	}
	mirrored, saved := mirror.received[0], repo.saved[0]
	if mirrored.RefEnstruCode != saved.RefEnstruCode || mirrored.RefUnitsCode != saved.RefUnitsCode ||
		mirrored.Year != saved.Year || string(mirrored.Data) != string(saved.Data) ||
		mirrored.MedianPrice == nil || *mirrored.MedianPrice != *saved.MedianPrice {
		t.Fatalf("mirrored %+v, saved %+v: want the same price", mirrored, *saved)
	}
}

func TestCollectDoesNotSaveAPriceTheMirrorRejected(t *testing.T) {
	t.Parallel()

	// A saved year is never fetched again, so saving it without the mirror
	// would leave the mirror without that price for good.
	repo := &fakePriceDataRepository{existingYears: allYearsExcept(2020)}
	mirror := &fakeMirror{repo: repo, err: errors.New("mirror unavailable")}
	price := 100.0
	svc := NewMirroringService(repo, reportClient(&price), mirror)

	err := svc.CollectForSingleEnstru(context.Background(), "123", "796")
	if err == nil || !strings.Contains(err.Error(), "mirror unavailable") {
		t.Fatalf("CollectForSingleEnstru() error = %v, want the mirror failure", err)
	}
	if len(repo.saved) != 0 {
		t.Fatalf("saved prices = %d, want 0", len(repo.saved))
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
