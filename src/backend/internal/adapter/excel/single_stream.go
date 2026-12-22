package excel

import (
	"context"
	"fmt"
	"io"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/analysis"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/indicator"
	suspiciouscontracts "github.com/QaraLabs/adalqarau/src/backend/internal/model/suspicious_contracts"
)

type BatchSource[T any] func(context.Context, func([]T) error) error

func generateSingleIndicatorExcelStream[T any](
	ctx context.Context,
	baseSheet string,
	maxDataRows int,
	headers []string,
	source BatchSource[T],
	buildRow func(T) []any,
	styles []xlsxCellStyle,
	hyperlinkColumns map[int]bool,
) (*io.PipeReader, error) {
	if source == nil {
		return nil, errorsNewNilSource(baseSheet)
	}
	reader, writer := io.Pipe()
	go func() {
		workbook := newStreamingXLSX(ctx, writer)
		err := writeSheetSeries(ctx, workbook, baseSheet, maxDataRows, headers, source, buildRow, styles, hyperlinkColumns)
		if err == nil {
			err = workbook.Close()
		}
		_ = writer.CloseWithError(err)
	}()
	return reader, nil
}

func errorsNewNilSource(sheet string) error {
	return fmt.Errorf("source for %s is nil", sheet)
}

func GenerateContractDiffBatchesExcelStream(ctx context.Context, source BatchSource[analysis.ContractDiff]) (*io.PipeReader, error) {
	return generateSingleIndicatorExcelStream(ctx, "Sheet1", contractDiffRowsPerSheet, []string{
		"ID", "Первый договор", "Ссылка первый", "Финальный договор", "Ссылка финальный",
		"Начальная сумма", "Финальная сумма", "Разница суммы контракта в %",
		"БИН Заказчика", "БИН Исполнителя", "Количество доп. соглашений",
		"Дата заключения последнего договора",
	}, source, buildContractDiffRow, []xlsxCellStyle{
		xlsxStyleText, xlsxStyleText, xlsxStyleText, xlsxStyleText, xlsxStyleText,
		xlsxStyleCurrency, xlsxStyleCurrency, xlsxStyleFloat, xlsxStyleText, xlsxStyleText,
		xlsxStyleNumber, xlsxStyleText,
	}, map[int]bool{3: true, 5: true})
}

func GenerateCustomerSupplierPairBatchesExcelStream(ctx context.Context, source BatchSource[analysis.CustomerSupplierPair]) (*io.PipeReader, error) {
	return generateSingleIndicatorExcelStream(ctx, "Sheet1", dataRowsPerSheet, []string{
		"ID", "БИН Заказчика", "БИН Исполнителя", "Количество общих сделок",
		"Процент общих сделок у заказчика %", "Процент общих сделок у поставщика %",
	}, source, buildCustomerSupplierPairRow, []xlsxCellStyle{
		xlsxStyleText, xlsxStyleText, xlsxStyleText, xlsxStyleNumber,
		xlsxStyleFloat, xlsxStyleFloat,
	}, nil)
}

func GenerateProblematicContractBatchesExcelStream(ctx context.Context, source BatchSource[analysis.ProblematicContract]) (*io.PipeReader, error) {
	return generateSingleIndicatorExcelStream(ctx, "Sheet1", dataRowsPerSheet, []string{
		"ID", "Номер договора", "Дата создания договора", "Дата оплаты договора", "Сумма оплаты",
		"Типа актов", "Фактическое торговое наименование", "БИН Заказчика", "БИН Исполнителя",
		"Дата заключения последнего договора",
	}, source, buildProblematicContractRow, []xlsxCellStyle{
		xlsxStyleText, xlsxStyleText, xlsxStyleText, xlsxStyleText, xlsxStyleFloat,
		xlsxStyleText, xlsxStyleText, xlsxStyleText, xlsxStyleText, xlsxStyleText,
	}, nil)
}

var dumpingExportHeaders = []string{
	"ID", "Ссылка", "Номер договора", "Процент демпинга %", "Запланированная сумма",
	"Сумма договора", "Фактическое торговое наименование", "БИН Заказчика",
	"БИН Исполнителя", "Регион", "Год", "Дата создания",
	"Дата заключения последнего договора",
}

var dumpingExportStyles = []xlsxCellStyle{
	xlsxStyleText, xlsxStyleText, xlsxStyleText, xlsxStyleFloat, xlsxStyleCurrency,
	xlsxStyleCurrency, xlsxStyleText, xlsxStyleText, xlsxStyleText, xlsxStyleText,
	xlsxStyleNumber, xlsxStyleText, xlsxStyleText,
}

func GenerateDumpingContractBatchesExcelStream(ctx context.Context, source BatchSource[analysis.DumpingContract]) (*io.PipeReader, error) {
	return generateSingleIndicatorExcelStream(ctx, "Sheet1", dumpingRowsPerSheet, dumpingExportHeaders, source,
		func(item analysis.DumpingContract) []any { return buildDumpingContractRowGeneric(&item) }, dumpingExportStyles, map[int]bool{2: true})
}

func GenerateMinimalDumpingContractBatchesExcelStream(ctx context.Context, source BatchSource[analysis.MinimalDumpingContract]) (*io.PipeReader, error) {
	return generateSingleIndicatorExcelStream(ctx, "Sheet1", dumpingRowsPerSheet, dumpingExportHeaders, source,
		func(item analysis.MinimalDumpingContract) []any { return buildDumpingContractRowGeneric(&item) }, dumpingExportStyles, map[int]bool{2: true})
}

func GenerateFrequentCobidderBatchesExcelStream(ctx context.Context, participantCount int32, source BatchSource[analysis.FrequentCobidder]) (*io.PipeReader, error) {
	headers := buildFrequentCobiddersHeaders(participantCount)
	binCount := max(int(participantCount), 2)
	styles := make([]xlsxCellStyle, 0, len(headers))
	styles = append(styles, makeStyles(1+binCount, xlsxStyleText)...)
	styles = append(styles, makeStyles(1+binCount, xlsxStyleNumber)...)
	styles = append(styles, makeStyles(binCount+1, xlsxStyleFloat)...)
	styles = append(styles, xlsxStyleText, xlsxStyleNumber)
	return generateSingleIndicatorExcelStream(ctx, "Sheet1", dataRowsPerSheet, headers, source,
		func(item analysis.FrequentCobidder) []any { return buildFrequentCobidderRow(item, participantCount) }, styles, nil)
}

func GenerateAnomalousPriceBatchesExcelStream(ctx context.Context, source BatchSource[export.AnomalousPrice]) (*io.PipeReader, error) {
	return generateSingleIndicatorExcelStream(ctx, "Sheet1", 65000, []string{
		"ID", "ID Договора", "Ссылка", "Код ТРУ", "Наименование ТРУ", "Ед. изм.",
		"Цена договора", "Медиана ЕНС-ТРУ", "Отклонение ЕНС-ТРУ %",
		"Медиана Госзакуп", "Отклонение Госзакуп %",
		"Сравниваемая цена", "Ед. изм. сравнения", "Нижний квартиль Госзакуп (Q1)",
		"Верхний квартиль Госзакуп (Q3)", "Граница сигнала", "Количество цен в группе",
		"БИН Заказчика", "БИН Исполнителя", "Регион", "Год",
	}, source, buildAnomalousPriceRow, []xlsxCellStyle{
		xlsxStyleText, xlsxStyleNumber, xlsxStyleText, xlsxStyleText, xlsxStyleText,
		xlsxStyleText, xlsxStyleCurrency, xlsxStyleCurrency, xlsxStyleFloat,
		xlsxStyleCurrency, xlsxStyleFloat,
		xlsxStyleCurrency, xlsxStyleText, xlsxStyleCurrency,
		xlsxStyleCurrency, xlsxStyleCurrency, xlsxStyleNumber,
		xlsxStyleText, xlsxStyleText, xlsxStyleText,
		xlsxStyleNumber,
	}, map[int]bool{3: true})
}

func GenerateContractFragmentationBatchesExcelStream(ctx context.Context, source BatchSource[analysis.ContractFragmentation]) (*io.PipeReader, error) {
	return generateSingleIndicatorExcelStream(ctx, "Sheet1", 65000, []string{
		"ID", "БИН Заказчика", "Наименование заказчика", "БИН Исполнителя", "Наименование исполнителя",
		"Код ЕНС-ТРУ", "Способ закупки", "Регион", "Год", "Месяц начала", "Месяц окончания",
		"Количество месяцев", "Количество договоров", "Общая сумма", "Средняя сумма в месяц",
	}, source, buildContractFragmentationRow, []xlsxCellStyle{
		xlsxStyleText, xlsxStyleText, xlsxStyleText, xlsxStyleText, xlsxStyleText,
		xlsxStyleText, xlsxStyleText, xlsxStyleText, xlsxStyleNumber, xlsxStyleText,
		xlsxStyleText, xlsxStyleNumber, xlsxStyleNumber, xlsxStyleCurrency,
		xlsxStyleCurrency,
	}, nil)
}

func GenerateSuspiciousContractBatchesExcelStream(ctx context.Context, source BatchSource[suspiciouscontracts.Contract]) (*io.PipeReader, error) {
	return generateSingleIndicatorExcelStream(ctx, "Sheet1", 65000, []string{
		"Номер договора", "ID договора", "БИН заказчика", "БИН поставщика", "Сумма договора", "ID статуса",
		"Балл риска", "Уровень риска", "Причина 1", "Причина 2", "Причина 3", "Дата обновления",
	}, source, buildSuspiciousContractRow, []xlsxCellStyle{
		xlsxStyleText, xlsxStyleText, xlsxStyleText, xlsxStyleText, xlsxStyleCurrency,
		xlsxStyleNumber, xlsxStyleNumber, xlsxStyleText, xlsxStyleText, xlsxStyleText,
		xlsxStyleText, xlsxStyleText,
	}, nil)
}

func GenerateSeasonalYearEndSpikeBatchesExcelStream(ctx context.Context, source BatchSource[indicator.SeasonalYearEndSpikeRecord]) (*io.PipeReader, error) {
	return generateSingleIndicatorExcelStream(ctx, "Sheet1", 65000, []string{
		"ID", "БИН заказчика", "Наименование заказчика", "БИН поставщика", "Наименование поставщика",
		"Год", "Регион", "Общая сумма", "Сумма за декабрь", "Доля декабря", "Количество договоров",
	}, source, func(item indicator.SeasonalYearEndSpikeRecord) []any {
		return []any{item.ID, item.Customer.BIN, item.Customer.Name, item.Supplier.BIN, item.Supplier.Name,
			item.Year, item.RegionID, item.TotalSum, item.DecemberSum, item.DecemberShare, item.ContractCount}
	}, []xlsxCellStyle{
		xlsxStyleText, xlsxStyleText, xlsxStyleText, xlsxStyleText, xlsxStyleText,
		xlsxStyleNumber, xlsxStyleText, xlsxStyleCurrency, xlsxStyleCurrency, xlsxStyleFloat, xlsxStyleNumber,
	}, nil)
}

func GenerateDuplicatePlanCostBatchesExcelStream(ctx context.Context, source BatchSource[indicator.DuplicatePlanCost]) (*io.PipeReader, error) {
	return generateSingleIndicatorExcelStream(ctx, "Sheet1", 65000, []string{
		"ID", "БИН заказчика", "Наименование заказчика", "БИН поставщика", "Наименование поставщика",
		"Год", "Регион", "Код ТРУ", "Наименование ТРУ", "Единица измерения", "Сумма", "Количество дублей",
	}, source, func(item indicator.DuplicatePlanCost) []any {
		return []any{item.ID, item.Customer.BIN, item.Customer.Name, item.Supplier.BIN, item.Supplier.Name,
			item.Year, item.RegionID, item.RefEnstruCode, item.RefEnstruName, item.RefUnitsCode, item.DuplicateSum, item.DuplicateCount}
	}, []xlsxCellStyle{
		xlsxStyleText, xlsxStyleText, xlsxStyleText, xlsxStyleText, xlsxStyleText,
		xlsxStyleNumber, xlsxStyleText, xlsxStyleText, xlsxStyleText, xlsxStyleText, xlsxStyleCurrency, xlsxStyleNumber,
	}, nil)
}

func GenerateUnitQuantityAnomalyBatchesExcelStream(ctx context.Context, source BatchSource[indicator.UnitQuantityAnomaly]) (*io.PipeReader, error) {
	return generateSingleIndicatorExcelStream(ctx, "Sheet1", 65000, []string{
		"ID", "ID договора", "ID позиции", "БИН заказчика", "Наименование заказчика", "БИН поставщика",
		"Наименование поставщика", "Год", "Регион", "Код ТРУ", "Наименование ТРУ", "Единица измерения",
		"Количество", "Сумма", "Цена за единицу", "Средняя цена группы", "Z-score", "Размер группы",
	}, source, func(item indicator.UnitQuantityAnomaly) []any {
		return []any{item.ID, item.ContractID, item.ContractPlanID, item.Customer.BIN, item.Customer.Name,
			item.Supplier.BIN, item.Supplier.Name, item.Year, item.RegionID, item.RefEnstruCode, item.RefEnstruName,
			item.RefUnitsCode, item.Quantity, item.Amount, item.UnitPrice, item.GroupAvgUnitPrice, item.Zscore, item.GroupSize}
	}, []xlsxCellStyle{
		xlsxStyleText, xlsxStyleNumber, xlsxStyleNumber, xlsxStyleText, xlsxStyleText, xlsxStyleText,
		xlsxStyleText, xlsxStyleNumber, xlsxStyleText, xlsxStyleText, xlsxStyleText, xlsxStyleText,
		xlsxStyleFloat, xlsxStyleCurrency, xlsxStyleCurrency, xlsxStyleCurrency, xlsxStyleFloat, xlsxStyleNumber,
	}, nil)
}

func GenerateRoadmapIndicatorBatchesExcelStream(ctx context.Context, source BatchSource[indicator.RoadmapExportRow]) (*io.PipeReader, error) {
	return generateSingleIndicatorExcelStream(ctx, "Sheet1", 65000, []string{
		"ID", "Ключ доказательства", "Доказательство", "БИН заказчика", "БИН поставщика",
		"Год", "Регион", "Дата расчета",
	}, source, func(item indicator.RoadmapExportRow) []any {
		return []any{item.ID, item.EvidenceKey, item.Evidence, item.CustomerBIN, item.SupplierBIN,
			item.Year, item.RegionID, item.CalculatedAt}
	}, []xlsxCellStyle{xlsxStyleText, xlsxStyleText, xlsxStyleText, xlsxStyleText,
		xlsxStyleText, xlsxStyleNumber, xlsxStyleNumber, xlsxStyleText}, nil)
}
