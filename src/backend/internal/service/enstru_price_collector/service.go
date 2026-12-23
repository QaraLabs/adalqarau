package enstrupricecollector

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/internal/infrastructure/logging"
	enstrupricedata "github.com/QaraLabs/adalqarau/src/backend/internal/model/enstru_price_data"
)

const (
	minYear         = 2016
	defaultUnitName = "Штука" // Fallback unit name
)

type Service struct {
	logger *slog.Logger
	prices ReferencePrices
	client PriceReportClient
	marker IngestionMarker
}

// ReferencePrices is the store of reference prices. Ingesting must be safe to
// repeat: a year that failed or has not ended is collected again.
type ReferencePrices interface {
	ExistingYears(ctx context.Context, enstru, unit string) ([]int, error)
	IngestReferencePrices(context.Context, []enstrupricedata.EnstruPriceData) error
}

// IngestionMarker records that facts are changing, so the nightly build runs.
type IngestionMarker interface {
	BumpIngestionGeneration(context.Context) error
}

type PriceReportClient interface {
	FetchPriceReport(
		ctx context.Context,
		enstru, unitCode, unitName string,
		year int,
	) (*enstrupricedata.PriceReport, error)
}

func NewService(logger *slog.Logger, prices ReferencePrices, client PriceReportClient, marker IngestionMarker) *Service {
	return &Service{logger: logging.Required(logger), prices: prices, client: client, marker: marker}
}

func (s *Service) fetchYear(
	ctx context.Context,
	enstruCode, unitCode string,
	year int,
) (enstrupricedata.EnstruPriceData, bool, error) {
	// Get unit name from unit code (simplified mapping)
	unitName := s.getUnitName(unitCode)

	s.logger.InfoContext(ctx, "Fetching price data",
		"enstru", enstruCode,
		"unit_code", unitCode,
		"unit_name", unitName,
		"year", year,
	)

	report, err := s.client.FetchPriceReport(ctx, enstruCode, unitCode, unitName, year)
	if err != nil {
		return enstrupricedata.EnstruPriceData{}, false, fmt.Errorf("fetch price report: %w", err)
	}
	report.UnitCode = unitCode

	if len(report.Records) == 0 {
		s.logger.WarnContext(ctx, "No records found",
			"enstru", enstruCode,
			"unit", unitCode,
			"year", year,
		)
		return enstrupricedata.EnstruPriceData{}, false, nil
	}

	return priceData(report), true, nil
}

func (s *Service) saveBatch(ctx context.Context, prices []enstrupricedata.EnstruPriceData) error {
	if len(prices) == 0 {
		return nil
	}
	if err := s.marker.BumpIngestionGeneration(ctx); err != nil {
		return fmt.Errorf("mark ingestion: %w", err)
	}
	if err := s.prices.IngestReferencePrices(ctx, prices); err != nil {
		return err
	}
	if err := s.marker.BumpIngestionGeneration(ctx); err != nil {
		return fmt.Errorf("mark ingestion: %w", err)
	}
	return nil
}

// priceData summarizes a report: the number of its records, and the median of
// their average contract prices as the reference price.
func priceData(report *enstrupricedata.PriceReport) enstrupricedata.EnstruPriceData {
	prices := make([]*float64, len(report.Records))
	for i, record := range report.Records {
		prices[i] = record.AvgPriceContract
	}
	return enstrupricedata.EnstruPriceData{
		RefEnstruCode: report.Enstru,
		RefUnitsCode:  report.UnitCode,
		Year:          report.Year,
		RecordCount:   len(report.Records),
		MedianPrice:   enstrupricedata.CalculateMedian(prices),
	}
}

// getUnitName returns the unit name for a given unit code.
// This is a simplified mapping based on common MKEI codes.
func (s *Service) getUnitName(unitCode string) string {
	// Common MKEI codes mapping
	unitNames := map[string]string{
		"796": "Штука",
		"166": "Килограмм",
		"112": "Литр",
		"006": "Метр",
		"168": "Тонна",
		"778": "Упаковка",
		"839": "Комплект",
		"876": "Услуга",
		"980": "Услуга",
		"004": "Грамм",
		"055": "Кубический метр",
	}

	if name, ok := unitNames[unitCode]; ok {
		return name
	}

	// Fallback to default
	return defaultUnitName
}

// CollectForSingleEnstru collects price data for a single ENSTRU and unit pair.
// It determines which years are missing and fetches data for those years.
func (s *Service) CollectForSingleEnstru(ctx context.Context, enstruCode, unitCode string) error {
	existingYears, err := s.prices.ExistingYears(ctx, enstruCode, unitCode)
	if err != nil {
		return fmt.Errorf("get existing years: %w", err)
	}

	var years []int
	for year := minYear; year <= time.Now().Year(); year++ {
		if !slices.Contains(existingYears, year) {
			years = append(years, year)
		}
	}
	return s.collectYears(ctx, enstruCode, unitCode, years)
}

// Refresh collects again the years that may have changed since the prices of
// the pair were last collected: the year of that collection, which had not
// ended, and every later one.
func (s *Service) Refresh(ctx context.Context, enstruCode, unitCode string, collectedAt time.Time) error {
	now := time.Now()
	var years []int
	for year := max(collectedAt.In(now.Location()).Year(), minYear); year <= now.Year(); year++ {
		years = append(years, year)
	}
	return s.collectYears(ctx, enstruCode, unitCode, years)
}

func (s *Service) collectYears(ctx context.Context, enstruCode, unitCode string, years []int) error {
	var fetchErrors []error
	collected := make([]enstrupricedata.EnstruPriceData, 0, len(years))

	for _, year := range years {
		data, hasRecords, err := s.fetchYear(ctx, enstruCode, unitCode, year)
		if err != nil {
			fetchErrors = append(fetchErrors, fmt.Errorf("year %d: %w", year, err))
			if ctx.Err() != nil {
				break
			}
			continue
		}
		if hasRecords {
			collected = append(collected, data)
		}
	}

	if len(collected) > 0 {
		if err := s.saveBatch(ctx, collected); err != nil {
			fetchErrors = append(fetchErrors, fmt.Errorf("save price data: %w", err))
		} else {
			s.logger.InfoContext(ctx, "Saved price data batch",
				"enstru", enstruCode,
				"unit", unitCode,
				"years_count", len(collected),
			)
		}
	}

	return errors.Join(fetchErrors...)
}
