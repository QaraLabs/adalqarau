package docx

import (
	"bytes"
	"fmt"
	"sort"
	"strconv"

	companyindicatorsmodel "github.com/QaraLabs/adalqarau/src/backend/internal/model/company_indicators"
	companyindicatorsservice "github.com/QaraLabs/adalqarau/src/backend/internal/service/company_indicators"
	"github.com/gomutex/godocx"
	godocxdoc "github.com/gomutex/godocx/docx"
)

const (
	sectionHeadingLevel   = uint(2)
	indicatorHeadingLevel = uint(3)
)

type CompanyReportRenderer struct{}

func NewCompanyReportRenderer() *CompanyReportRenderer {
	return &CompanyReportRenderer{}
}

func (*CompanyReportRenderer) RenderCompanyReport(report companyindicatorsservice.CompanyReportDocument) ([]byte, error) {
	document, err := godocx.NewDocument()
	if err != nil {
		return nil, fmt.Errorf("create docx document: %w", err)
	}
	defer func() { _ = document.Close() }()

	if _, err = document.AddHeading("Отчет по индикаторам коррупционных рисков", 1); err != nil {
		return nil, fmt.Errorf("add report title: %w", err)
	}
	if report.Company != nil {
		document.AddParagraph(fmt.Sprintf("БИН: %s", report.Company.BIN))
		document.AddParagraph(fmt.Sprintf("Организация: %s", report.Company.FullNameRu))
	}
	document.AddParagraph(fmt.Sprintf("Финансовый год: %d", report.Year))
	document.AddParagraph(fmt.Sprintf("Дата формирования: %s", report.GeneratedAt.Format("2006-01-02 15:04")))
	document.AddParagraph(fmt.Sprintf("Автор: %s", report.Author))
	document.AddEmptyParagraph()

	if err = writeSummarySection(document, report.Summary, report.Indicators); err != nil {
		return nil, err
	}
	if err = writeIndicatorSections(document, report.Appearances); err != nil {
		return nil, err
	}

	var output bytes.Buffer
	if _, err = document.WriteTo(&output); err != nil {
		return nil, fmt.Errorf("write docx output: %w", err)
	}
	return output.Bytes(), nil
}

func writeSummarySection(
	document *godocxdoc.RootDoc,
	summary *companyindicatorsmodel.IndicatorSummary,
	indicators []companyindicatorsmodel.IndicatorType,
) error {
	if _, err := document.AddHeading("Общая статистика", sectionHeadingLevel); err != nil {
		return fmt.Errorf("add summary heading: %w", err)
	}
	table := document.AddTable()
	table.Style("TableGrid")
	header := table.AddRow()
	header.AddCell().AddParagraph("").AddText("Индикатор").Bold(true)
	header.AddCell().AddParagraph("").AddText("Количество").Bold(true)

	var total int32
	for _, indicator := range indicators {
		count := indicatorCount(summary, indicator)
		total += count
		row := table.AddRow()
		row.AddCell().AddParagraph(indicatorLabel(indicator))
		row.AddCell().AddParagraph(strconv.Itoa(int(count)))
	}
	totalRow := table.AddRow()
	totalRow.AddCell().AddParagraph("").AddText("ИТОГО").Bold(true)
	totalRow.AddCell().AddParagraph("").AddText(strconv.Itoa(int(total))).Bold(true)
	document.AddEmptyParagraph()
	return nil
}

func indicatorCount(summary *companyindicatorsmodel.IndicatorSummary, indicator companyindicatorsmodel.IndicatorType) int32 {
	if summary == nil {
		return 0
	}
	switch indicator {
	case companyindicatorsmodel.IndicatorSuperDumping:
		return summary.DumpingContractsCount
	case companyindicatorsmodel.IndicatorMinimalDumping:
		return summary.MinimalDumpingContractsCount
	case companyindicatorsmodel.IndicatorContractSumIncrease:
		return summary.ContractDiffCount
	case companyindicatorsmodel.IndicatorContractFragmentation:
		return summary.ContractFragmentationCount
	case companyindicatorsmodel.IndicatorPartnershipIntensity:
		return summary.CustomerSupplierPairCount
	case companyindicatorsmodel.IndicatorAcceleratedPayments:
		return summary.ProblematicContractsCount
	case companyindicatorsmodel.IndicatorJointBidders:
		return summary.FrequentCobiddersCount
	case companyindicatorsmodel.IndicatorAnomalousPrices:
		return summary.AnomalousPricesCount
	default:
		for _, stat := range summary.IndicatorStats {
			if stat.IndicatorType == indicator {
				return stat.SelectedYearCount
			}
		}
		return 0
	}
}

func writeIndicatorSections(document *godocxdoc.RootDoc, appearances []companyindicatorsmodel.IndicatorAppearance) error {
	if _, err := document.AddHeading("Детализация по индикаторам", sectionHeadingLevel); err != nil {
		return fmt.Errorf("add details heading: %w", err)
	}
	if len(appearances) == 0 {
		document.AddParagraph("По компании не найдено детальных вхождений индикаторов.")
		return nil
	}

	grouped := make(map[companyindicatorsmodel.IndicatorType][]companyindicatorsmodel.IndicatorAppearance)
	for _, appearance := range appearances {
		grouped[appearance.IndicatorType] = append(grouped[appearance.IndicatorType], appearance)
	}
	keys := make([]companyindicatorsmodel.IndicatorType, 0, len(grouped))
	for key := range grouped {
		keys = append(keys, key)
	}
	sort.Slice(keys, func(i, j int) bool { return indicatorLabel(keys[i]) < indicatorLabel(keys[j]) })
	for _, key := range keys {
		items := grouped[key]
		sort.Slice(items, func(i, j int) bool { return items[i].CreatedAt > items[j].CreatedAt })
		if _, err := document.AddHeading(
			fmt.Sprintf("%s (%d)", indicatorLabel(key), len(items)),
			indicatorHeadingLevel,
		); err != nil {
			return fmt.Errorf("add indicator heading: %w", err)
		}
		for index := range items {
			document.AddParagraph(fmt.Sprintf("%d) %s", index+1, formatAppearanceLine(items[index])))
		}
		document.AddEmptyParagraph()
	}
	return nil
}

func indicatorLabel(indicator companyindicatorsmodel.IndicatorType) string {
	labels := map[companyindicatorsmodel.IndicatorType]string{
		companyindicatorsmodel.IndicatorSuperDumping:               "Значительная скидка от плановой суммы",
		companyindicatorsmodel.IndicatorMinimalDumping:             "Цена почти без снижения",
		companyindicatorsmodel.IndicatorContractSumIncrease:        "Рост суммы договора после заключения",
		companyindicatorsmodel.IndicatorContractFragmentation:      "Дробление договоров у одного поставщика",
		companyindicatorsmodel.IndicatorPartnershipIntensity:       "Концентрация договоров заказчик–поставщик",
		companyindicatorsmodel.IndicatorAcceleratedPayments:        "Первый платёж вскоре после заключения",
		companyindicatorsmodel.IndicatorJointBidders:               "Повторное совместное участие поставщиков",
		companyindicatorsmodel.IndicatorAnomalousPrices:            "Отклонение от медианной цены",
		companyindicatorsmodel.IndicatorSeasonalYearEndSpike:       "Концентрация платежей в конце года",
		companyindicatorsmodel.IndicatorDuplicatePlanCosts:         "Дублирующиеся позиции плана",
		companyindicatorsmodel.IndicatorUnitQuantityAnomalies:      "Статистический выброс цены за единицу ТРУ",
		companyindicatorsmodel.IndicatorDirectAwardConcentration:   "Концентрация прямых закупок у поставщика",
		companyindicatorsmodel.IndicatorRepeatedNeed:               "Точное повторение оплаченной потребности",
		companyindicatorsmodel.IndicatorMultiSupplierFragmentation: "Краткосрочное дробление потребности",
		companyindicatorsmodel.IndicatorPaymentWithoutAct:          "Оплата при отсутствии акта в данных",
		companyindicatorsmodel.IndicatorSharedSupplierContacts:     "Совпадающие контакты поставщиков",
		companyindicatorsmodel.IndicatorAnomalousPrepayment:        "Выброс высокой предоплаты",
	}
	if label := labels[indicator]; label != "" {
		return label
	}
	return "Неизвестный индикатор"
}

func formatAppearanceLine(appearance companyindicatorsmodel.IndicatorAppearance) string {
	base := fmt.Sprintf("год: %d, роль: %s", appearance.Year, appearance.Role)
	if appearance.CounterpartyBIN != "" || appearance.CounterpartyName != "" {
		base += fmt.Sprintf(", контрагент: %s (%s)", appearance.CounterpartyName, appearance.CounterpartyBIN)
	}
	switch details := appearance.Details.(type) {
	case companyindicatorsmodel.DumpingContractAppearance:
		return fmt.Sprintf("%s, демпинг: %.2f%%, план: %.2f, контракт: %.2f", base, details.DumpingPercentage, details.TotalPlannedSum, details.TotalContractSum)
	case companyindicatorsmodel.ContractDiffAppearance:
		return fmt.Sprintf("%s, изменение: %.2f%%, договоров в цепочке: %d", base, details.ContractSumDiffPercent, details.ContractCount)
	case companyindicatorsmodel.ContractFragmentationAppearance:
		return fmt.Sprintf("%s, код ТРУ: %s, сумма: %.2f, договоров: %d", base, details.RefEnstruCode, details.TotalSum, details.ContractCount)
	case companyindicatorsmodel.CustomerSupplierPairAppearance:
		return fmt.Sprintf("%s, контрактов: %d, %% заказчика: %.2f, %% поставщика: %.2f", base, details.Count, details.CustomerPercentage, details.SupplierPercentage)
	case companyindicatorsmodel.ProblematicContractAppearance:
		return fmt.Sprintf("%s, договор: %s, дата оплаты: %s, сумма оплаты: %.2f", base, details.ContractNumberSys, details.PayDate, details.PaySum)
	case companyindicatorsmodel.FrequentCobiddersAppearance:
		return fmt.Sprintf("%s, совместных тендеров: %d, max %%: %.2f", base, details.JointTenderCount, details.MaxPercentage)
	case companyindicatorsmodel.AnomalousPricesAppearance:
		return fmt.Sprintf("%s, договор ID: %d, фактическая цена: %.2f", base, details.ContractID, details.ActualPrice)
	default:
		return base
	}
}

var _ companyindicatorsservice.CompanyReportRenderer = (*CompanyReportRenderer)(nil)
