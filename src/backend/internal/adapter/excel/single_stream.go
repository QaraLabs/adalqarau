package excel

import (
	"context"
	"fmt"
	"io"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/analysis"
	suspiciouscontracts "github.com/QaraLabs/adalqarau/src/backend/internal/model/suspicious_contracts"
	anomalousprices "github.com/QaraLabs/adalqarau/src/backend/internal/service/anomalous_prices"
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
		"Статус", "Причина", "Дата заключения последнего договора",
	}, source, buildContractDiffRow, []xlsxCellStyle{
		xlsxStyleText, xlsxStyleText, xlsxStyleText, xlsxStyleText, xlsxStyleText,
		xlsxStyleCurrency, xlsxStyleCurrency, xlsxStyleFloat, xlsxStyleText, xlsxStyleText,
		xlsxStyleNumber, xlsxStyleText, xlsxStyleText, xlsxStyleText,
	}, map[int]bool{3: true, 5: true})
}

func GenerateCustomerSupplierPairBatchesExcelStream(ctx context.Context, source BatchSource[analysis.CustomerSupplierPair]) (*io.PipeReader, error) {
	return generateSingleIndicatorExcelStream(ctx, "Sheet1", dataRowsPerSheet, []string{
		"ID", "БИН Заказчика", "БИН Исполнителя", "Количество общих сделок",
		"Процент общих сделок у заказчика %", "Процент общих сделок у поставщика %",
		"Скрытые записи (менее 70% или менее 5 сделок)",
	}, source, buildCustomerSupplierPairRow, []xlsxCellStyle{
		xlsxStyleText, xlsxStyleText, xlsxStyleText, xlsxStyleNumber,
		xlsxStyleFloat, xlsxStyleFloat, xlsxStyleText,
	}, nil)
}

func GenerateProblematicContractBatchesExcelStream(ctx context.Context, source BatchSource[analysis.ProblematicContract]) (*io.PipeReader, error) {
	return generateSingleIndicatorExcelStream(ctx, "Sheet1", dataRowsPerSheet, []string{
		"ID", "Номер договора", "Дата создания договора", "Дата оплаты договора", "Сумма оплаты",
		"Типа актов", "Фактическое торговое наименование", "БИН Заказчика", "БИН Исполнителя",
		"Статус", "Причина", "Дата заключения последнего договора",
	}, source, buildProblematicContractRow, []xlsxCellStyle{
		xlsxStyleText, xlsxStyleText, xlsxStyleText, xlsxStyleText, xlsxStyleFloat,
		xlsxStyleText, xlsxStyleText, xlsxStyleText, xlsxStyleText, xlsxStyleText,
		xlsxStyleText, xlsxStyleText,
	}, nil)
}

var dumpingExportHeaders = []string{
	"ID", "Ссылка", "Номер договора", "Процент демпинга %", "Запланированная сумма",
	"Сумма договора", "Фактическое торговое наименование", "БИН Заказчика",
	"БИН Исполнителя", "Регион", "Год", "Статус", "Причина", "Дата создания",
	"Дата заключения последнего договора",
}

var dumpingExportStyles = []xlsxCellStyle{
	xlsxStyleText, xlsxStyleText, xlsxStyleText, xlsxStyleFloat, xlsxStyleCurrency,
	xlsxStyleCurrency, xlsxStyleText, xlsxStyleText, xlsxStyleText, xlsxStyleText,
	xlsxStyleNumber, xlsxStyleText, xlsxStyleText, xlsxStyleText, xlsxStyleText,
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
	binCount := int(participantCount)
	if binCount < 2 {
		binCount = 2
	}
	styles := make([]xlsxCellStyle, 0, len(headers))
	styles = append(styles, makeStyles(1+binCount, xlsxStyleText)...)
	styles = append(styles, makeStyles(1+binCount, xlsxStyleNumber)...)
	styles = append(styles, makeStyles(binCount+1, xlsxStyleFloat)...)
	styles = append(styles, xlsxStyleText, xlsxStyleNumber, xlsxStyleText, xlsxStyleText)
	return generateSingleIndicatorExcelStream(ctx, "Sheet1", dataRowsPerSheet, headers, source,
		func(item analysis.FrequentCobidder) []any { return buildFrequentCobidderRow(item, participantCount) }, styles, nil)
}

func GenerateAnomalousPriceBatchesExcelStream(ctx context.Context, source BatchSource[anomalousprices.AnomalousPrice]) (*io.PipeReader, error) {
	return generateSingleIndicatorExcelStream(ctx, "Sheet1", 65000, []string{
		"ID", "ID Договора", "Ссылка", "Код ТРУ", "Наименование ТРУ", "Ед. изм.",
		"Цена договора", "Медиана ЕНС-ТРУ", "Отклонение ЕНС-ТРУ %",
		"Медиана Госзакуп", "Отклонение Госзакуп %",
		"БИН Заказчика", "БИН Исполнителя", "Регион", "Год", "Статус", "Причина",
	}, source, buildAnomalousPriceRow, []xlsxCellStyle{
		xlsxStyleNumber, xlsxStyleNumber, xlsxStyleText, xlsxStyleText, xlsxStyleText,
		xlsxStyleText, xlsxStyleCurrency, xlsxStyleCurrency, xlsxStyleFloat,
		xlsxStyleCurrency, xlsxStyleFloat, xlsxStyleText, xlsxStyleText, xlsxStyleText,
		xlsxStyleNumber, xlsxStyleText, xlsxStyleText,
	}, map[int]bool{3: true})
}

func GenerateContractFragmentationBatchesExcelStream(ctx context.Context, source BatchSource[analysis.ContractFragmentation]) (*io.PipeReader, error) {
	return generateSingleIndicatorExcelStream(ctx, "Sheet1", 65000, []string{
		"ID", "БИН Заказчика", "Наименование заказчика", "БИН Исполнителя", "Наименование исполнителя",
		"Код ЕНС-ТРУ", "Способ закупки", "Регион", "Год", "Месяц начала", "Месяц окончания",
		"Количество месяцев", "Количество договоров", "Общая сумма", "Средняя сумма в месяц", "Статус", "Причина",
	}, source, buildContractFragmentationRow, []xlsxCellStyle{
		xlsxStyleNumber, xlsxStyleText, xlsxStyleText, xlsxStyleText, xlsxStyleText,
		xlsxStyleText, xlsxStyleText, xlsxStyleText, xlsxStyleNumber, xlsxStyleText,
		xlsxStyleText, xlsxStyleNumber, xlsxStyleNumber, xlsxStyleCurrency,
		xlsxStyleCurrency, xlsxStyleText, xlsxStyleText,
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
