package enstrupricecollector

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	model "github.com/QaraLabs/adalqarau/src/backend/internal/model/enstru_price_data"
	enstru_price_data "github.com/QaraLabs/adalqarau/src/backend/internal/repository/enstru_price_data"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/logger"
)

const (
	defaultBatchSize = 100
	minYear          = 2016
	defaultUnitName  = "Штука" // Fallback unit name
	defaultUnitCode  = "796"   // Fallback unit code (Штука)
)

type Service struct {
	repo      *enstru_price_data.Repository
	client    PriceReportClient
	batchSize int
}

type PriceReportClient interface {
	FetchPriceReport(
		ctx context.Context,
		enstru, unitCode, unitName string,
		year int,
	) (*model.PriceReport, error)
}

func NewService(repo *enstru_price_data.Repository, client PriceReportClient) *Service {
	return &Service{
		repo:      repo,
		client:    client,
		batchSize: defaultBatchSize,
	}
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

func (s *Service) collectForEnstru(ctx context.Context, enstru struct {
	RefEnstruCode string
	RefUnitsCode  string
}, currentYear int) error {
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

	// Collect data for missing years
	for year := minYear; year <= currentYear; year++ {
		if existingYearsMap[year] {
			logger.Debug(ctx, "Skipping existing year",
				"enstru", enstru.RefEnstruCode,
				"unit", enstru.RefUnitsCode,
				"year", year,
			)
			continue
		}

		if fetchErr := s.fetchAndSaveYear(
			ctx,
			enstru.RefEnstruCode,
			enstru.RefUnitsCode,
			year,
		); fetchErr != nil {
			logger.Error(ctx, "Failed to fetch year",
				"enstru", enstru.RefEnstruCode,
				"unit", enstru.RefUnitsCode,
				"year", year,
				logger.WithError(fetchErr),
			)
			// Continue with next year instead of failing
			continue
		}
	}

	return nil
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

	if len(report.Records) == 0 {
		logger.Warn(ctx, "No records found",
			"enstru", enstruCode,
			"unit", unitCode,
			"year", year,
		)
		return nil
	}

	if saveErr := s.repo.SavePriceReport(ctx, report); saveErr != nil {
		return fmt.Errorf("save price report: %w", saveErr)
	}

	logger.Info(ctx, "Saved price data",
		"enstru", enstruCode,
		"unit", unitCode,
		"year", year,
		"records_count", len(report.Records),
	)

	return nil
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
	const op = "enstru_price_collector.Service.CollectForSingleEnstru"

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

	// Collect data for missing years
	for year := minYear; year <= currentYear; year++ {
		if existingYearsMap[year] {
			logger.Debug(ctx, "Skipping existing year",
				slog.String("operation", op),
				"enstru", enstruCode,
				"unit", unitCode,
				"year", year,
			)
			continue
		}

		if fetchErr := s.fetchAndSaveYear(ctx, enstruCode, unitCode, year); fetchErr != nil {
			logger.Error(ctx, "Failed to fetch year",
				slog.String("operation", op),
				"enstru", enstruCode,
				"unit", unitCode,
				"year", year,
				logger.WithError(fetchErr),
			)
			// Continue with next year instead of failing
			continue
		}
	}

	return nil
}
