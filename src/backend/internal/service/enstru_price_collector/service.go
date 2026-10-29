package enstrupricecollector

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"time"

	model "github.com/QaraLabs/adalqarau/src/backend/internal/model/enstru_price_data"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/logger"
)

const (
	defaultBatchSize = 100
	minYear          = 2016
	defaultUnitName  = "Штука" // Fallback unit name
	defaultUnitCode  = "796"   // Fallback unit code (Штука)
)

type Service struct {
	repo      PriceDataRepository
	client    PriceReportClient
	batchSize int
	// mirror is nil when no second store is configured.
	mirror ReferencePriceMirror
}

type PriceDataRepository interface {
	GetDistinctEnstruCodes(ctx context.Context, limit, offset int) ([]model.EnstruWithUnit, error)
	GetExistingYears(ctx context.Context, enstru, unit string) ([]int, error)
	UpsertPriceData(ctx context.Context, data *model.EnstruPriceData) error
}

// ReferencePriceMirror receives every reference price the collector stores,
// so a second store holds the same prices. Calls must be safe to repeat.
type ReferencePriceMirror interface {
	IngestReferencePrices(context.Context, []model.EnstruPriceData) error
}

type PriceReportClient interface {
	FetchPriceReport(
		ctx context.Context,
		enstru, unitCode, unitName string,
		year int,
	) (*model.PriceReport, error)
}

func NewService(repo PriceDataRepository, client PriceReportClient) *Service {
	return &Service{
		repo:      repo,
		client:    client,
		batchSize: defaultBatchSize,
	}
}

// NewMirroringService is NewService with a second store that receives every
// saved price. A mirror failure fails the save, so the year is fetched and
// sent again by a later run instead of the stores drifting apart.
func NewMirroringService(
	repo PriceDataRepository,
	client PriceReportClient,
	mirror ReferencePriceMirror,
) *Service {
	service := NewService(repo, client)
	service.mirror = mirror
	return service
}

// CollectPrices collects price data for a batch of ENSTRU codes.
// Returns the number of ENSTRU codes processed in this batch.
func (s *Service) CollectPrices(ctx context.Context, offset int) (int, error) {
	const op = "enstru_price_collector.Service.CollectPrices"

	start := time.Now()

	// Get batch of ENSTRU codes
	enstruCodes, err := s.repo.GetDistinctEnstruCodes(ctx, s.batchSize, offset)
	if err != nil {
		return 0, fmt.Errorf("get distinct enstru codes: %w", err)
	}

	if len(enstruCodes) == 0 {
		logger.Info(ctx, "No more ENSTRU codes to process")
		return 0, nil
	}

	logger.Info(ctx, "Processing ENSTRU batch",
		slog.String("operation", op),
		"batch_size", len(enstruCodes),
		"offset", offset,
	)

	currentYear := time.Now().Year()
	successCount := 0
	errorCount := 0

	for _, enstru := range enstruCodes {
		if collectErr := s.collectForEnstru(ctx, enstru, currentYear); collectErr != nil {
			logger.Error(ctx, "Failed to collect for ENSTRU",
				slog.String("operation", op),
				"enstru", enstru.RefEnstruCode,
				"unit", enstru.RefUnitsCode,
				logger.WithError(collectErr),
			)
			errorCount++
			// Continue with next ENSTRU instead of failing the whole batch
			continue
		}
		successCount++
	}

	logger.Info(ctx, "Completed ENSTRU batch",
		slog.String("operation", op),
		"total", len(enstruCodes),
		"success", successCount,
		"errors", errorCount,
		"duration_ms", time.Since(start).Milliseconds(),
	)

	return len(enstruCodes), nil
}

func (s *Service) collectForEnstru(
	ctx context.Context,
	enstru model.EnstruWithUnit,
	currentYear int,
) error {
	// Get existing years
	existingYears, err := s.repo.GetExistingYears(ctx, enstru.RefEnstruCode, enstru.RefUnitsCode)
	if err != nil {
		return fmt.Errorf("get existing years: %w", err)
	}

	// Create a map of existing years for fast lookup
	existingYearsMap := make(map[int]bool)
	for _, year := range existingYears {
		existingYearsMap[year] = true
	}

	return s.collectMissingYears(
		ctx,
		enstru.RefEnstruCode,
		enstru.RefUnitsCode,
		existingYearsMap,
		currentYear,
	)
}

func (s *Service) fetchAndSaveYear(
	ctx context.Context,
	enstruCode, unitCode string,
	year int,
) error {
	// Get unit name from unit code (simplified mapping)
	unitName := s.getUnitName(unitCode)

	logger.Info(ctx, "Fetching price data",
		"enstru", enstruCode,
		"unit_code", unitCode,
		"unit_name", unitName,
		"year", year,
	)

	report, err := s.client.FetchPriceReport(ctx, enstruCode, unitCode, unitName, year)
	if err != nil {
		return fmt.Errorf("fetch price report: %w", err)
	}
	report.UnitCode = unitCode

	if len(report.Records) == 0 {
		logger.Warn(ctx, "No records found",
			"enstru", enstruCode,
			"unit", unitCode,
			"year", year,
		)
		return nil
	}

	data, err := priceData(report)
	if err != nil {
		return fmt.Errorf("summarize price report: %w", err)
	}

	// The mirror is written first. A year is collected only while PostgreSQL
	// lacks it, so a price saved there before a failed mirror call would
	// never be sent again. In this order a failed year stays missing in
	// PostgreSQL, and the next run fetches and sends it again.
	if s.mirror != nil {
		if mirrorErr := s.mirror.IngestReferencePrices(ctx, []model.EnstruPriceData{*data}); mirrorErr != nil {
			return fmt.Errorf("mirror price data: %w", mirrorErr)
		}
	}
	if saveErr := s.repo.UpsertPriceData(ctx, data); saveErr != nil {
		return fmt.Errorf("save price data: %w", saveErr)
	}

	logger.Info(ctx, "Saved price data",
		"enstru", enstruCode,
		"unit", unitCode,
		"year", year,
		"records_count", len(report.Records),
	)

	return nil
}

// priceData summarizes a report as it is stored: every record, and the median
// of the records' average contract prices as the reference price.
func priceData(report *model.PriceReport) (*model.EnstruPriceData, error) {
	prices := make([]*float64, len(report.Records))
	for i, record := range report.Records {
		prices[i] = record.AvgPriceContract
	}

	records, err := json.Marshal(report.Records)
	if err != nil {
		return nil, fmt.Errorf("marshal records: %w", err)
	}

	return &model.EnstruPriceData{
		RefEnstruCode: report.Enstru,
		RefUnitsCode:  report.UnitCode,
		Year:          report.Year,
		Data:          records,
		MedianPrice:   model.CalculateMedian(prices),
	}, nil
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
	currentYear := time.Now().Year()

	// Get existing years
	existingYears, err := s.repo.GetExistingYears(ctx, enstruCode, unitCode)
	if err != nil {
		return fmt.Errorf("get existing years: %w", err)
	}

	// Create a map of existing years for fast lookup
	existingYearsMap := make(map[int]bool)
	for _, year := range existingYears {
		existingYearsMap[year] = true
	}

	return s.collectMissingYears(ctx, enstruCode, unitCode, existingYearsMap, currentYear)
}

func (s *Service) collectMissingYears(
	ctx context.Context,
	enstruCode, unitCode string,
	existingYears map[int]bool,
	currentYear int,
) error {
	var fetchErrors []error

	for year := minYear; year <= currentYear; year++ {
		if existingYears[year] {
			logger.Debug(ctx, "Skipping existing year",
				"enstru", enstruCode,
				"unit", unitCode,
				"year", year,
			)
			continue
		}

		if err := s.fetchAndSaveYear(ctx, enstruCode, unitCode, year); err != nil {
			fetchErrors = append(fetchErrors, fmt.Errorf("year %d: %w", year, err))
			if ctx.Err() != nil {
				break
			}
		}
	}

	return errors.Join(fetchErrors...)
}
