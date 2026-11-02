package unloadexcel

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"testing"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/analysis"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
	indicatormodel "github.com/QaraLabs/adalqarau/src/backend/internal/model/indicator"
	suspiciouscontracts "github.com/QaraLabs/adalqarau/src/backend/internal/model/suspicious_contracts"
	"github.com/stretchr/testify/require"
)

func TestEveryIndividualIndicatorUsesSnapshot(t *testing.T) {
	expected := errors.New("snapshot unavailable")
	s := &Service{logger: slog.New(slog.DiscardHandler), secretKey: "test", allIndicatorsDeadline: time.Minute,
		workbookRenderer: snapshotFailureRenderer{}, riskIndicators: snapshotRiskSource{},
		openIndicatorSnapshot: func(context.Context, time.Duration) (IndicatorExportSources, func() error, error) {
			return IndicatorExportSources{}, nil, expected
		}}
	for indicator := export.IndicatorUnknown + 1; indicator <= export.IndicatorAnomalousPrepayment; indicator++ {
		if indicator == export.IndicatorAllIndicators || indicator == export.IndicatorDeprecatedPrepaymentMultiplier {
			continue
		}
		t.Run(indicator.GetIndicatorName(), func(t *testing.T) {
			_, _, err := s.generateExcelFile(t.Context(), export.Unload{ID: 1, Indicator: indicator})
			require.ErrorIs(t, err, expected)
		})
	}
}

type snapshotRiskSource struct{ RiskIndicatorExportSource }
type snapshotFailureRenderer struct{ WorkbookRenderer }

func snapshotFailureStream[T any](ctx context.Context, source BatchSource[T]) (*io.PipeReader, error) {
	return nil, source(ctx, func([]T) error { return nil })
}

func (snapshotFailureRenderer) ContractDiffs(ctx context.Context, source BatchSource[analysis.ContractDiff]) (*io.PipeReader, error) {
	return snapshotFailureStream(ctx, source)
}

func (snapshotFailureRenderer) CustomerSupplierPairs(ctx context.Context, source BatchSource[analysis.CustomerSupplierPair]) (*io.PipeReader, error) {
	return snapshotFailureStream(ctx, source)
}

func (snapshotFailureRenderer) ProblematicContracts(ctx context.Context, source BatchSource[analysis.ProblematicContract]) (*io.PipeReader, error) {
	return snapshotFailureStream(ctx, source)
}

func (snapshotFailureRenderer) DumpingContracts(ctx context.Context, source BatchSource[analysis.DumpingContract]) (*io.PipeReader, error) {
	return snapshotFailureStream(ctx, source)
}

func (snapshotFailureRenderer) MinimalDumpingContracts(ctx context.Context, source BatchSource[analysis.MinimalDumpingContract]) (*io.PipeReader, error) {
	return snapshotFailureStream(ctx, source)
}

func (snapshotFailureRenderer) FrequentCobidders(ctx context.Context, _ int32, source BatchSource[analysis.FrequentCobidder]) (*io.PipeReader, error) {
	return snapshotFailureStream(ctx, source)
}

func (snapshotFailureRenderer) AnomalousPrices(ctx context.Context, source BatchSource[export.AnomalousPrice]) (*io.PipeReader, error) {
	return snapshotFailureStream(ctx, source)
}

func (snapshotFailureRenderer) ContractFragmentations(ctx context.Context, source BatchSource[analysis.ContractFragmentation]) (*io.PipeReader, error) {
	return snapshotFailureStream(ctx, source)
}

func (snapshotFailureRenderer) SuspiciousContracts(ctx context.Context, source BatchSource[suspiciouscontracts.Contract]) (*io.PipeReader, error) {
	return snapshotFailureStream(ctx, source)
}

func (snapshotFailureRenderer) SeasonalYearEndSpikes(ctx context.Context, source BatchSource[indicatormodel.SeasonalYearEndSpikeRecord]) (*io.PipeReader, error) {
	return snapshotFailureStream(ctx, source)
}

func (snapshotFailureRenderer) DuplicatePlanCosts(ctx context.Context, source BatchSource[indicatormodel.DuplicatePlanCost]) (*io.PipeReader, error) {
	return snapshotFailureStream(ctx, source)
}

func (snapshotFailureRenderer) UnitQuantityAnomalies(ctx context.Context, source BatchSource[indicatormodel.UnitQuantityAnomaly]) (*io.PipeReader, error) {
	return snapshotFailureStream(ctx, source)
}

func (snapshotFailureRenderer) RoadmapIndicator(ctx context.Context, source BatchSource[indicatormodel.RoadmapExportRow]) (*io.PipeReader, error) {
	return snapshotFailureStream(ctx, source)
}
