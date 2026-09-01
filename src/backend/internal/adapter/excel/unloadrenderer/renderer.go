package unloadrenderer

import (
	"context"
	"io"

	"github.com/QaraLabs/adalqarau/src/backend/internal/adapter/excel"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/analysis"
	modelcontract "github.com/QaraLabs/adalqarau/src/backend/internal/model/contract"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
	indicatormodel "github.com/QaraLabs/adalqarau/src/backend/internal/model/indicator"
	suspiciouscontracts "github.com/QaraLabs/adalqarau/src/backend/internal/model/suspicious_contracts"
	unloadexcel "github.com/QaraLabs/adalqarau/src/backend/internal/service/unload_excel"
)

type Renderer struct {
	spoolBudget *excel.SpoolBudget
}

var (
	_ unloadexcel.WorkbookRenderer = (*Renderer)(nil)
	_ unloadexcel.SpoolBudget      = (*excel.SpoolBudget)(nil)
)

func New(spoolBudget *excel.SpoolBudget) *Renderer {
	return &Renderer{spoolBudget: spoolBudget}
}

func (r *Renderer) ContractDiffs(ctx context.Context, source unloadexcel.BatchSource[analysis.ContractDiff]) (*io.PipeReader, error) {
	return excel.GenerateContractDiffBatchesExcelStream(ctx, excel.BatchSource[analysis.ContractDiff](source))
}

func (r *Renderer) CustomerSupplierPairs(ctx context.Context, source unloadexcel.BatchSource[analysis.CustomerSupplierPair]) (*io.PipeReader, error) {
	return excel.GenerateCustomerSupplierPairBatchesExcelStream(ctx, excel.BatchSource[analysis.CustomerSupplierPair](source))
}

func (r *Renderer) ProblematicContracts(ctx context.Context, source unloadexcel.BatchSource[analysis.ProblematicContract]) (*io.PipeReader, error) {
	return excel.GenerateProblematicContractBatchesExcelStream(ctx, excel.BatchSource[analysis.ProblematicContract](source))
}

func (r *Renderer) AllIndicators(ctx context.Context, sources unloadexcel.AllIndicatorsSources) (*io.PipeReader, error) {
	return excel.GenerateAllIndicatorsExcelStream(ctx, toExcelAllIndicatorsSources(sources, r.spoolBudget))
}

func (r *Renderer) DumpingContracts(ctx context.Context, source unloadexcel.BatchSource[analysis.DumpingContract]) (*io.PipeReader, error) {
	return excel.GenerateDumpingContractBatchesExcelStream(ctx, excel.BatchSource[analysis.DumpingContract](source))
}

func (r *Renderer) MinimalDumpingContracts(ctx context.Context, source unloadexcel.BatchSource[analysis.MinimalDumpingContract]) (*io.PipeReader, error) {
	return excel.GenerateMinimalDumpingContractBatchesExcelStream(ctx, excel.BatchSource[analysis.MinimalDumpingContract](source))
}

func (r *Renderer) FrequentCobidders(ctx context.Context, participantCount int32, source unloadexcel.BatchSource[analysis.FrequentCobidder]) (*io.PipeReader, error) {
	return excel.GenerateFrequentCobidderBatchesExcelStream(ctx, participantCount, excel.BatchSource[analysis.FrequentCobidder](source))
}

func (r *Renderer) AnomalousPrices(ctx context.Context, source unloadexcel.BatchSource[export.AnomalousPrice]) (*io.PipeReader, error) {
	return excel.GenerateAnomalousPriceBatchesExcelStream(ctx, excel.BatchSource[export.AnomalousPrice](source))
}

func (r *Renderer) ContractFragmentations(ctx context.Context, source unloadexcel.BatchSource[analysis.ContractFragmentation]) (*io.PipeReader, error) {
	return excel.GenerateContractFragmentationBatchesExcelStream(ctx, excel.BatchSource[analysis.ContractFragmentation](source))
}

func (r *Renderer) SuspiciousContracts(ctx context.Context, source unloadexcel.BatchSource[suspiciouscontracts.Contract]) (*io.PipeReader, error) {
	return excel.GenerateSuspiciousContractBatchesExcelStream(ctx, excel.BatchSource[suspiciouscontracts.Contract](source))
}

func (r *Renderer) SeasonalYearEndSpikes(ctx context.Context, source unloadexcel.BatchSource[indicatormodel.SeasonalYearEndSpikeRecord]) (*io.PipeReader, error) {
	return excel.GenerateSeasonalYearEndSpikeBatchesExcelStream(ctx, excel.BatchSource[indicatormodel.SeasonalYearEndSpikeRecord](source))
}

func (r *Renderer) DuplicatePlanCosts(ctx context.Context, source unloadexcel.BatchSource[indicatormodel.DuplicatePlanCost]) (*io.PipeReader, error) {
	return excel.GenerateDuplicatePlanCostBatchesExcelStream(ctx, excel.BatchSource[indicatormodel.DuplicatePlanCost](source))
}

func (r *Renderer) UnitQuantityAnomalies(ctx context.Context, source unloadexcel.BatchSource[indicatormodel.UnitQuantityAnomaly]) (*io.PipeReader, error) {
	return excel.GenerateUnitQuantityAnomalyBatchesExcelStream(ctx, excel.BatchSource[indicatormodel.UnitQuantityAnomaly](source))
}

func (r *Renderer) RoadmapIndicator(ctx context.Context, source unloadexcel.BatchSource[indicatormodel.RoadmapExportRow]) (*io.PipeReader, error) {
	return excel.GenerateRoadmapIndicatorBatchesExcelStream(ctx, excel.BatchSource[indicatormodel.RoadmapExportRow](source))
}

func toExcelAllIndicatorsSources(sources unloadexcel.AllIndicatorsSources, spoolBudget *excel.SpoolBudget) excel.AllIndicatorsSources {
	converted := excel.AllIndicatorsSources{
		SpoolBudget:             spoolBudget,
		ContractDiffs:           excel.BatchSource[analysis.ContractDiff](sources.ContractDiffs),
		CustomerSupplierPairs:   excel.BatchSource[analysis.CustomerSupplierPair](sources.CustomerSupplierPairs),
		ProblematicContracts:    excel.BatchSource[analysis.ProblematicContract](sources.ProblematicContracts),
		DumpingContracts:        excel.BatchSource[analysis.DumpingContract](sources.DumpingContracts),
		MinimalDumpingContracts: excel.BatchSource[analysis.MinimalDumpingContract](sources.MinimalDumpingContracts),
		Contracts:               excel.BatchSource[modelcontract.Contract](sources.Contracts),
		ContractPayments:        excel.BatchSource[modelcontract.Payment](sources.ContractPayments),
	}
	if sources.Open != nil {
		converted.Open = func(ctx context.Context) (excel.AllIndicatorsSources, func() error, error) {
			opened, closeOpened, err := sources.Open(ctx)
			if err != nil {
				return excel.AllIndicatorsSources{}, nil, err
			}
			return toExcelAllIndicatorsSources(opened, spoolBudget), closeOpened, nil
		}
	}
	return converted
}
