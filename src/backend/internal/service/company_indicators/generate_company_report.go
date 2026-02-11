package company_indicators

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"codeberg.org/go-pdf/fpdf"

	pb "github.com/DACA-Project/daca/src/backend/internal/pb/company_indicators/v1"
	pbshared "github.com/DACA-Project/daca/src/backend/internal/pb/shared/v1"
	"github.com/DACA-Project/daca/src/backend/internal/tools/context_info"
	"github.com/DACA-Project/daca/src/backend/internal/tools/human_error"
)

const (
	reportPageLimit      = int32(200)
	reportMaxRowsPerType = 30

	pdfMarginMM       = 12.0
	pdfBottomMarginMM = 12.0

	pdfTitleFontSize       = 16.0
	pdfSectionTitleSize    = 13.0
	pdfSubsectionTitleSize = 12.0
	pdfBodyFontSize        = 11.0
	pdfSmallFontSize       = 10.0

	pdfTitleLineHeight   = 8.0
	pdfSectionLineHeight = 7.0
	pdfBodyLineHeight    = 6.0
	pdfSmallLineHeight   = 5.0
	pdfDefaultSpacingMM  = 2.0

	pdfFontDejaVu     = "DejaVu"
	pdfFontDejaVuBold = "DejaVuBold"
)

func (s *Service) GenerateCompanyReport(
	ctx context.Context,
	req *pb.GenerateCompanyReportRequest,
) (*pb.GenerateCompanyReportResponse, error) {
	if s.reportStorage == nil {
		return nil, human_error.Internal(nil, "Хранилище отчетов не настроено")
	}

	bin := strings.TrimSpace(req.GetBin())
	if bin == "" {
		return nil, human_error.BadRequest(nil, "БИН компании не может быть пустым")
	}

	summaryResp, err := s.GetCompanyIndicatorsSummary(
		ctx,
		&pb.GetCompanyIndicatorsSummaryRequest{Bin: bin},
	)
	if err != nil {
		return nil, err
	}

	appearances, err := s.getAllAppearancesForReport(ctx, bin)
	if err != nil {
		return nil, err
	}

	author := "system"
	if info, infoErr := context_info.GetContextInfo(ctx); infoErr == nil && info != nil {
		author = info.Username
	}

	pdfBytes, err := buildCompanyReportPDF(summaryResp, appearances, author)
	if err != nil {
		return nil, human_error.Internal(err, "Не удалось сформировать PDF-отчет")
	}

	bucket := s.reportStorage.GetBucket()
	timestamp := time.Now().UTC().Format("20060102_150405")
	key := fmt.Sprintf("reports/company/%s/company_report_%s_%s.pdf", bin, bin, timestamp)

	if _, err = s.reportStorage.UploadFile(ctx, bucket, key, pdfBytes, "application/pdf"); err != nil {
		return nil, human_error.Internal(err, "Не удалось сохранить PDF-отчет")
	}

	url, err := s.reportStorage.GetPermanentFileURL(bucket, key)
	if err != nil {
		return nil, human_error.Internal(err, "Не удалось получить ссылку на PDF-отчет")
	}

	return &pb.GenerateCompanyReportResponse{Url: url}, nil
}

func (s *Service) getAllAppearancesForReport(
	ctx context.Context,
	bin string,
) ([]*pb.IndicatorAppearance, error) {
	all := make([]*pb.IndicatorAppearance, 0, reportPageLimit)

	for page := int32(1); ; page++ {
		resp, err := s.GetCompanyIndicators(
			ctx,
			&pb.GetCompanyIndicatorsRequest{
				Bin: bin,
				Pagination: &pbshared.PaginationRequest{
					Page:  page,
					Limit: reportPageLimit,
				},
			},
		)
		if err != nil {
			return nil, err
		}

		all = append(all, resp.GetAppearances()...)

		totalPages := int32(1)
		if resp.GetPage() != nil && resp.GetPage().GetTotalPages() > 0 {
			totalPages = resp.GetPage().GetTotalPages()
		}

		if page >= totalPages {
			break
		}
	}

	return all, nil
}

func buildCompanyReportPDF(
	summaryResp *pb.GetCompanyIndicatorsSummaryResponse,
	appearances []*pb.IndicatorAppearance,
	author string,
) ([]byte, error) {
	pdf := fpdf.New("P", "mm", "A4", "")
	pdf.SetMargins(pdfMarginMM, pdfMarginMM, pdfMarginMM)
	pdf.SetAutoPageBreak(true, pdfBottomMarginMM)
	pdf.AddPage()

	fontFamily, boldFamily := registerReportFonts(pdf)

	pdf.SetFont(boldFamily, "", pdfTitleFontSize)
	pdf.MultiCell(
		0,
		pdfTitleLineHeight,
		"Отчет по индикаторам коррупционных рисков",
		"",
		"L",
		false,
	)
	pdf.Ln(1)

	pdf.SetFont(fontFamily, "", pdfBodyFontSize)
	pdf.MultiCell(
		0,
		pdfBodyLineHeight,
		fmt.Sprintf("БИН: %s", summaryResp.GetCompany().GetBin()),
		"",
		"L",
		false,
	)
	pdf.MultiCell(
		0,
		pdfBodyLineHeight,
		fmt.Sprintf("Организация: %s", summaryResp.GetCompany().GetFullName()),
		"",
		"L",
		false,
	)
	pdf.MultiCell(
		0,
		pdfBodyLineHeight,
		fmt.Sprintf("Дата формирования: %s", time.Now().Format("2006-01-02 15:04")),
		"",
		"L",
		false,
	)
	pdf.MultiCell(0, pdfBodyLineHeight, fmt.Sprintf("Автор: %s", author), "", "L", false)
	pdf.Ln(pdfDefaultSpacingMM)

	writeSummarySection(pdf, fontFamily, boldFamily, summaryResp.GetSummary())
	writeIndicatorSections(pdf, fontFamily, boldFamily, appearances)

	var buf bytes.Buffer
	if err := pdf.Output(&buf); err != nil {
		return nil, fmt.Errorf("generate pdf output: %w", err)
	}

	return buf.Bytes(), nil
}

func registerReportFonts(pdf *fpdf.Fpdf) (string, string) {
	regularCandidates := []string{
		"/usr/share/fonts/TTF/DejaVuSans.ttf",
		"/usr/share/fonts/truetype/dejavu/DejaVuSans.ttf",
	}
	boldCandidates := []string{
		"/usr/share/fonts/TTF/DejaVuSans-Bold.ttf",
		"/usr/share/fonts/truetype/dejavu/DejaVuSans-Bold.ttf",
	}

	regularPath := firstExistingPath(regularCandidates)
	boldPath := firstExistingPath(boldCandidates)
	if regularPath == "" {
		return "Helvetica", "Helvetica"
	}

	pdf.AddUTF8Font(pdfFontDejaVu, "", regularPath)
	if boldPath != "" {
		pdf.AddUTF8Font(pdfFontDejaVuBold, "", boldPath)
		return pdfFontDejaVu, pdfFontDejaVuBold
	}

	return pdfFontDejaVu, pdfFontDejaVu
}

func firstExistingPath(candidates []string) string {
	for _, candidate := range candidates {
		if candidate == "" {
			continue
		}
		if _, err := os.Stat(filepath.Clean(candidate)); err == nil {
			return candidate
		}
	}
	return ""
}

func writeSummarySection(
	pdf *fpdf.Fpdf,
	fontFamily string,
	boldFamily string,
	summary *pb.IndicatorSummary,
) {
	pdf.SetFont(boldFamily, "", pdfSectionTitleSize)
	pdf.MultiCell(0, pdfSectionLineHeight, "Общая статистика", "", "L", false)
	pdf.Ln(1)

	lines := []string{
		fmt.Sprintf("Всего индикаторов: %d", summary.GetTotalCount()),
		fmt.Sprintf("Супер демпинг: %d", summary.GetDumpingContractsCount()),
		fmt.Sprintf("Минимальный демпинг: %d", summary.GetMinimalDumpingContractsCount()),
		fmt.Sprintf("Увеличение суммы контракта: %d", summary.GetContractDiffCount()),
		fmt.Sprintf("Фрагментация контрактов: %d", summary.GetContractFragmentationCount()),
		fmt.Sprintf("Интенсивность партнерства: %d", summary.GetCustomerSupplierPairCount()),
		fmt.Sprintf("Ускоренные оплаты: %d", summary.GetProblematicContractsCount()),
		fmt.Sprintf("Совместные участники: %d", summary.GetFrequentCobiddersCount()),
		fmt.Sprintf("Аномальные цены: %d", summary.GetAnomalousPricesCount()),
	}

	pdf.SetFont(fontFamily, "", pdfBodyFontSize)
	for _, line := range lines {
		pdf.MultiCell(0, pdfBodyLineHeight, "- "+line, "", "L", false)
	}
	pdf.Ln(pdfDefaultSpacingMM)
}

func writeIndicatorSections(
	pdf *fpdf.Fpdf,
	fontFamily string,
	boldFamily string,
	appearances []*pb.IndicatorAppearance,
) {
	if len(appearances) == 0 {
		pdf.SetFont(fontFamily, "", pdfBodyFontSize)
		pdf.MultiCell(
			0,
			pdfBodyLineHeight,
			"По компании не найдено детальных вхождений индикаторов.",
			"",
			"L",
			false,
		)
		return
	}

	grouped := map[pbshared.SortIndicator][]*pb.IndicatorAppearance{}
	for _, appearance := range appearances {
		key := appearance.GetIndicatorType()
		grouped[key] = append(grouped[key], appearance)
	}

	keys := make([]pbshared.SortIndicator, 0, len(grouped))
	for key := range grouped {
		keys = append(keys, key)
	}

	sort.Slice(keys, func(i, j int) bool {
		return indicatorLabel(keys[i]) < indicatorLabel(keys[j])
	})

	pdf.SetFont(boldFamily, "", pdfSectionTitleSize)
	pdf.MultiCell(0, pdfSectionLineHeight, "Детализация по индикаторам", "", "L", false)
	pdf.Ln(1)

	for _, key := range keys {
		items := grouped[key]
		sort.Slice(items, func(i, j int) bool {
			return items[i].GetCreatedAt() > items[j].GetCreatedAt()
		})

		limit := len(items)
		if limit > reportMaxRowsPerType {
			limit = reportMaxRowsPerType
		}

		pdf.SetFont(boldFamily, "", pdfSubsectionTitleSize)
		pdf.MultiCell(
			0,
			pdfBodyLineHeight,
			fmt.Sprintf("%s (%d)", indicatorLabel(key), len(items)),
			"",
			"L",
			false,
		)

		pdf.SetFont(fontFamily, "", pdfSmallFontSize)
		for idx := range limit {
			line := formatAppearanceLine(items[idx])
			pdf.MultiCell(0, pdfSmallLineHeight, fmt.Sprintf("%d) %s", idx+1, line), "", "L", false)
		}

		if len(items) > limit {
			pdf.MultiCell(
				0,
				pdfSmallLineHeight,
				fmt.Sprintf("... и еще %d записей", len(items)-limit),
				"",
				"L",
				false,
			)
		}
		pdf.Ln(pdfDefaultSpacingMM)
	}
}

func indicatorLabel(indicator pbshared.SortIndicator) string {
	switch indicator {
	case pbshared.SortIndicator_SORT_INDICATOR_CONTRACT_SUM_INCREASE:
		return "Увеличение суммы контракта"
	case pbshared.SortIndicator_SORT_INDICATOR_PARTNERSHIP_INTENSITY:
		return "Интенсивность партнерства"
	case pbshared.SortIndicator_SORT_INDICATOR_ACCELERATED_PAYMENTS:
		return "Ускоренное согласование оплаты"
	case pbshared.SortIndicator_SORT_INDICATOR_SUPER_DUMPING:
		return "Супер демпинг"
	case pbshared.SortIndicator_SORT_INDICATOR_MINIMAL_DUMPING:
		return "Минимальный демпинг"
	case pbshared.SortIndicator_SORT_INDICATOR_JOINT_BIDDERS:
		return "Совместные участники"
	case pbshared.SortIndicator_SORT_INDICATOR_ANOMALOUS_PRICES:
		return "Аномальные цены"
	case pbshared.SortIndicator_SORT_INDICATOR_CONTRACT_FRAGMENTATION:
		return "Фрагментация контрактов"
	case pbshared.SortIndicator_SORT_INDICATOR_ALL:
		return "Все индикаторы"
	case pbshared.SortIndicator_SORT_INDICATOR_UNSPECIFIED:
		return "Индикатор не указан"
	default:
		return "Неизвестный индикатор"
	}
}

func formatAppearanceLine(appearance *pb.IndicatorAppearance) string {
	counterparty := appearance.GetCounterparty()
	counterpartyPart := ""
	if counterparty != nil {
		counterpartyPart = fmt.Sprintf(
			"контрагент: %s (%s)",
			counterparty.GetName(),
			counterparty.GetBin(),
		)
	}

	role := strings.TrimPrefix(appearance.GetRole().String(), "COMPANY_ROLE_")
	base := fmt.Sprintf("год: %d, роль: %s", appearance.GetYear(), role)
	if counterpartyPart != "" {
		base += ", " + counterpartyPart
	}

	details := appearance.GetDetails()
	if details == nil {
		return base
	}

	switch {
	case details.GetDumpingContract() != nil:
		d := details.GetDumpingContract()
		return fmt.Sprintf(
			"%s, демпинг: %.2f%%, план: %.2f, контракт: %.2f",
			base,
			d.GetDumpingPercentage(),
			d.GetTotalPlannedSum(),
			d.GetTotalContractSum(),
		)
	case details.GetContractDiff() != nil:
		d := details.GetContractDiff()
		return fmt.Sprintf(
			"%s, изменение: %.2f%%, договоров в цепочке: %d",
			base,
			d.GetContractSumDiffPercent(),
			d.GetContractCount(),
		)
	case details.GetContractFragmentation() != nil:
		d := details.GetContractFragmentation()
		return fmt.Sprintf(
			"%s, код ТРУ: %s, сумма: %.2f, договоров: %d",
			base,
			d.GetRefEnstruCode(),
			d.GetTotalSum(),
			d.GetContractCount(),
		)
	case details.GetCustomerSupplierPair() != nil:
		d := details.GetCustomerSupplierPair()
		return fmt.Sprintf(
			"%s, контрактов: %d, %% заказчика: %.2f, %% поставщика: %.2f",
			base,
			d.GetCount(),
			d.GetCustomerPercentage(),
			d.GetSupplierPercentage(),
		)
	case details.GetProblematicContract() != nil:
		d := details.GetProblematicContract()
		return fmt.Sprintf(
			"%s, договор: %s, дата оплаты: %s, сумма оплаты: %.2f",
			base,
			d.GetContractNumberSys(),
			d.GetPayDate(),
			d.GetPaySum(),
		)
	case details.GetFrequentCobidders() != nil:
		d := details.GetFrequentCobidders()
		return fmt.Sprintf(
			"%s, совместных тендеров: %d, max %%: %.2f",
			base,
			d.GetJointTenderCount(),
			d.GetMaxPercentage(),
		)
	case details.GetAnomalousPrices() != nil:
		d := details.GetAnomalousPrices()
		return fmt.Sprintf(
			"%s, договор ID: %d, фактическая цена: %.2f",
			base,
			d.GetContractId(),
			d.GetActualPrice(),
		)
	default:
		return base
	}
}
