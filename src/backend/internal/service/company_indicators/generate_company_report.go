package companyindicators

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/url"
	"path"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/gomutex/godocx"
	"github.com/gomutex/godocx/docx"
	"github.com/google/uuid"

	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/company_indicators/v1"
	pbshared "github.com/QaraLabs/adalqarau/src/backend/internal/pb/shared/v1"
	context_info "github.com/QaraLabs/adalqarau/src/backend/internal/tools/context_info"
	human_error "github.com/QaraLabs/adalqarau/src/backend/internal/tools/human_error"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/logger"
)

const (
	reportPageLimit = int32(200)

	reportContentTypeDOCX = "application/vnd.openxmlformats-officedocument.wordprocessingml.document"

	reportSectionHeadingLevel   = uint(2)
	reportIndicatorHeadingLevel = uint(3)
)

func reportIndicatorsInOrder() []pbshared.SortIndicator {
	return []pbshared.SortIndicator{
		pbshared.SortIndicator_SORT_INDICATOR_SUPER_DUMPING,
		pbshared.SortIndicator_SORT_INDICATOR_MINIMAL_DUMPING,
		pbshared.SortIndicator_SORT_INDICATOR_CONTRACT_SUM_INCREASE,
		pbshared.SortIndicator_SORT_INDICATOR_CONTRACT_FRAGMENTATION,
		pbshared.SortIndicator_SORT_INDICATOR_PARTNERSHIP_INTENSITY,
		pbshared.SortIndicator_SORT_INDICATOR_ACCELERATED_PAYMENTS,
		pbshared.SortIndicator_SORT_INDICATOR_JOINT_BIDDERS,
		pbshared.SortIndicator_SORT_INDICATOR_ANOMALOUS_PRICES,
		pbshared.SortIndicator_SORT_INDICATOR_SEASONAL_YEAR_END_SPIKE,
		pbshared.SortIndicator_SORT_INDICATOR_DUPLICATE_PLAN_COSTS,
		pbshared.SortIndicator_SORT_INDICATOR_UNIT_QUANTITY_ANOMALIES,
		pbshared.SortIndicator_SORT_INDICATOR_DIRECT_AWARD_CONCENTRATION,
		pbshared.SortIndicator_SORT_INDICATOR_REPEATED_NEED,
		pbshared.SortIndicator_SORT_INDICATOR_MULTI_SUPPLIER_FRAGMENTATION,
		pbshared.SortIndicator_SORT_INDICATOR_PAYMENT_WITHOUT_ACT,
		pbshared.SortIndicator_SORT_INDICATOR_SHARED_SUPPLIER_CONTACTS,
		pbshared.SortIndicator_SORT_INDICATOR_ANOMALOUS_PREPAYMENT,
	}
}

type companyReportPlan struct {
	bin                string
	year               int32
	selectedIndicators []pbshared.SortIndicator
	author             string
	reportDate         time.Time
	regionsScope       string
	indicatorsScope    string
	bucket             string
	e2eRunID           string
}

func (s *Service) GenerateCompanyReport(
	ctx context.Context,
	req *pb.GenerateCompanyReportRequest,
) (*pb.GenerateCompanyReportResponse, error) {
	const op = "company_indicators.Service.GenerateCompanyReport"

	plan, err := s.normalizeCompanyReportRequest(ctx, req)
	if err != nil {
		return nil, err
	}

	cachedResp, foundInCache, err := s.tryGetCachedCompanyReport(
		ctx,
		plan.bin,
		plan.author,
		plan.reportDate,
		plan.regionsScope,
		plan.indicatorsScope,
		plan.bucket,
	)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}
	if foundInCache {
		return cachedResp, nil
	}

	reportURL, err := s.generateAndStoreCompanyReport(ctx, plan)
	if err != nil {
		return nil, err
	}

	s.notifyCompanyReportGenerated(ctx, plan.author, plan.bin, reportURL)
	return &pb.GenerateCompanyReportResponse{Url: reportURL}, nil
}

func (s *Service) normalizeCompanyReportRequest(
	ctx context.Context,
	req *pb.GenerateCompanyReportRequest,
) (companyReportPlan, error) {
	const op = "company_indicators.Service.GenerateCompanyReport"

	if s.reportStorage == nil {
		return companyReportPlan{}, human_error.Internal(nil, "Хранилище отчетов не настроено")
	}

	bin := strings.TrimSpace(req.GetBin())
	if bin == "" {
		return companyReportPlan{}, human_error.BadRequest(nil, "БИН компании не может быть пустым")
	}

	requestedIndicators := normalizeRequestedIndicators(nil)
	year := int32(0)
	if req.GetBody() != nil {
		requestedIndicators = normalizeRequestedIndicators(req.GetBody().GetIndicators())
		year = req.GetBody().GetYear()
	}
	if year <= 0 {
		return companyReportPlan{}, human_error.BadRequest(nil, "Необходимо указать год")
	}

	selectedIndicators, accessScope, err := s.effectiveReportIndicators(ctx, requestedIndicators)
	if err != nil {
		return companyReportPlan{}, fmt.Errorf("%s: indicator access: %w", op, err)
	}
	if len(selectedIndicators) == 0 {
		return companyReportPlan{}, human_error.AccessDenied(
			nil,
			"Запрошенные индикаторы недоступны для вашей роли",
		)
	}

	author, regionsScope := reportRequestContext(ctx)
	e2eRunID := ""
	if context_info.IsE2E(ctx) {
		e2eRunID = context_info.E2ERunID(ctx)
		if _, parseErr := uuid.Parse(e2eRunID); parseErr != nil {
			return companyReportPlan{}, human_error.Internal(
				parseErr,
				"Некорректный идентификатор тестового запуска",
			)
		}
	}
	return companyReportPlan{
		bin:                bin,
		year:               year,
		selectedIndicators: selectedIndicators,
		author:             author,
		reportDate:         currentUTCDate(),
		regionsScope:       regionsScope,
		indicatorsScope: fmt.Sprintf(
			"%d:%s:%s",
			year,
			accessScope,
			indicatorsScopeKey(selectedIndicators),
		),
		bucket:   s.reportStorage.GetBucket(),
		e2eRunID: e2eRunID,
	}, nil
}

func (s *Service) generateAndStoreCompanyReport(
	ctx context.Context,
	plan companyReportPlan,
) (string, error) {
	const op = "company_indicators.Service.GenerateCompanyReport"

	summaryResp, err := s.GetCompanyIndicatorsSummary(
		ctx,
		&pb.GetCompanyIndicatorsSummaryRequest{Bin: plan.bin, Year: &plan.year},
	)
	if err != nil {
		return "", fmt.Errorf("%s: %w", op, err)
	}

	appearances, err := s.getAllAppearancesForReport(
		ctx,
		plan.bin,
		plan.year,
		plan.selectedIndicators,
	)
	if err != nil {
		return "", fmt.Errorf("%s: %w", op, err)
	}

	reportBytes, err := buildCompanyReportDOCX(
		summaryResp,
		appearances,
		plan.author,
		plan.selectedIndicators,
	)
	if err != nil {
		return "", human_error.Internal(err, "Не удалось сформировать DOCX-отчет")
	}

	dateKey := plan.reportDate.Format("20060102")
	createdAt := time.Now().UTC()
	key := fmt.Sprintf(
		"reports/company/%s/%s/company_report_%s_%s_%s_%d.docx",
		plan.bin,
		dateKey,
		plan.bin,
		dateKey,
		reportScopeHash(plan.regionsScope, plan.indicatorsScope),
		createdAt.Unix(),
	)
	if plan.e2eRunID != "" {
		key = path.Join("e2e", plan.e2eRunID, key)
		if s.reportCacheRepo == nil {
			return "", human_error.Internal(nil, "Хранилище учета E2E-объектов не настроено")
		}
		if err = s.reportCacheRepo.TrackE2EObject(ctx, plan.bucket, key); err != nil {
			return "", human_error.Internal(err, "Не удалось зарегистрировать E2E-отчет")
		}
	}

	if _, err = s.reportStorage.UploadFile(
		ctx,
		plan.bucket,
		key,
		reportBytes,
		reportContentTypeDOCX,
	); err != nil {
		return "", human_error.Internal(err, "Не удалось сохранить DOCX-отчет")
	}
	if plan.e2eRunID != "" {
		if err = s.reportCacheRepo.MarkE2EObjectUploaded(ctx, plan.bucket, key); err != nil {
			return "", human_error.Internal(err, "Не удалось подтвердить сохранение E2E-отчета")
		}
	}

	s.saveCompanyReportCache(
		ctx,
		plan.bin,
		plan.reportDate,
		plan.regionsScope,
		plan.indicatorsScope,
		plan.bucket,
		key,
		plan.author,
	)

	reportURL, err := s.reportStorage.GetPermanentFileURL(plan.bucket, key)
	if err != nil {
		return "", human_error.Internal(err, "Не удалось получить ссылку на DOCX-отчет")
	}
	return appendCreatedAtUnix(reportURL, createdAt), nil
}

func (s *Service) tryGetCachedCompanyReport(
	ctx context.Context,
	bin string,
	author string,
	reportDate time.Time,
	regionsScope string,
	indicatorsScope string,
	defaultBucket string,
) (*pb.GenerateCompanyReportResponse, bool, error) {
	if s.reportCacheRepo == nil {
		return nil, false, nil
	}

	cachedBucket, cachedObjectKey, cachedCreatedAt, cacheErr := s.reportCacheRepo.GetDailyCompanyReport(
		ctx,
		bin,
		reportDate,
		regionsScope,
		indicatorsScope,
	)
	if cacheErr != nil {
		logger.Warn(
			ctx,
			"Failed to read cached company report, generating a new one",
			logger.WithError(cacheErr),
			logger.WithSafeString("bin", bin),
		)
		return nil, false, nil
	}

	if strings.TrimSpace(cachedObjectKey) == "" {
		return nil, false, nil
	}

	bucket := defaultBucket
	if strings.TrimSpace(cachedBucket) != "" {
		bucket = cachedBucket
	}

	exists, existsErr := s.reportStorage.FileExists(ctx, bucket, cachedObjectKey)
	if existsErr != nil {
		logger.Warn(
			ctx,
			"Failed to check cached company report existence, generating a new one",
			logger.WithError(existsErr),
			logger.WithSafeString("bin", bin),
		)
		return nil, false, nil
	}

	if !exists {
		logger.Warn(
			ctx,
			"Cached company report missing in storage, generating a new one",
			logger.WithSafeString("bin", bin),
		)
		return nil, false, nil
	}

	url, err := s.reportStorage.GetPermanentFileURL(bucket, cachedObjectKey)
	if err != nil {
		return nil, false, human_error.Internal(
			err,
			"Не удалось получить ссылку на кэшированный DOCX-отчет",
		)
	}
	if !cachedCreatedAt.IsZero() {
		url = appendCreatedAtUnix(url, cachedCreatedAt)
	}

	s.notifyCompanyReportGenerated(ctx, author, bin, url)

	return &pb.GenerateCompanyReportResponse{Url: url}, true, nil
}

func appendCreatedAtUnix(rawURL string, createdAt time.Time) string {
	if rawURL == "" || createdAt.IsZero() {
		return rawURL
	}

	parsed, err := url.Parse(rawURL)
	if err != nil {
		return rawURL
	}

	query := parsed.Query()
	query.Set("v", strconv.FormatInt(createdAt.Unix(), 10))
	parsed.RawQuery = query.Encode()

	return parsed.String()
}

func (s *Service) saveCompanyReportCache(
	ctx context.Context,
	bin string,
	reportDate time.Time,
	regionsScope string,
	indicatorsScope string,
	bucket string,
	objectKey string,
	author string,
) {
	if s.reportCacheRepo == nil {
		return
	}

	if cacheErr := s.reportCacheRepo.UpsertDailyCompanyReport(
		ctx,
		bin,
		reportDate,
		regionsScope,
		indicatorsScope,
		bucket,
		objectKey,
		author,
	); cacheErr != nil {
		logger.Warn(
			ctx,
			"Failed to save company report cache entry",
			logger.WithError(cacheErr),
			logger.WithSafeString("bin", bin),
		)
	}
}

func (s *Service) notifyCompanyReportGenerated(
	ctx context.Context,
	author string,
	bin string,
	url string,
) {
	if s.reportNotifier == nil {
		return
	}

	if err := s.reportNotifier.NotifyCompanyReportGenerated(ctx, author, bin, url); err != nil {
		logger.Error(
			ctx,
			"Failed to send telegram notification for company report generation",
			logger.WithError(err),
			logger.WithSafeString("bin", bin),
		)
	}
}

func reportRequestContext(ctx context.Context) (string, string) {
	author := "system"
	var regionsScope string

	if info, infoErr := context_info.GetContextInfo(ctx); infoErr == nil && info != nil {
		if strings.TrimSpace(info.Username) != "" {
			author = info.Username
		}

		regionsScope = regionsScopeKey(info.Regions.ToInt32s())
	} else if regions, ok := context_info.GetRegions(ctx); ok {
		regionsScope = regionsScopeKey(regions.ToInt32s())
	}

	if regionsScope == "" {
		regionsScope = "no_regions"
	}

	return author, regionsScope
}

func regionsScopeKey(regions []int32) string {
	if len(regions) == 0 {
		return ""
	}

	unique := make(map[int32]struct{}, len(regions))
	for _, regionID := range regions {
		unique[regionID] = struct{}{}
	}

	sortedRegions := make([]int32, 0, len(unique))
	for regionID := range unique {
		sortedRegions = append(sortedRegions, regionID)
	}
	sort.Slice(sortedRegions, func(i, j int) bool {
		return sortedRegions[i] < sortedRegions[j]
	})

	parts := make([]string, 0, len(sortedRegions))
	for _, regionID := range sortedRegions {
		parts = append(parts, strconv.FormatInt(int64(regionID), 10))
	}

	return strings.Join(parts, ",")
}

func (s *Service) effectiveReportIndicators(
	ctx context.Context,
	requested []pbshared.SortIndicator,
) ([]pbshared.SortIndicator, string, error) {
	roles, ok := context_info.GetRoles(ctx)
	if ok && roles.IsAdmin() {
		accessible, err := s.repo.AccessibleAdminGatedIndicators(ctx)
		if err != nil {
			return nil, "", err
		}
		effective := make([]pbshared.SortIndicator, 0, len(requested))
		for _, indicator := range requested {
			if !isAdminOnlyReportIndicator(indicator) || accessible[indicator] {
				effective = append(effective, indicator)
			}
		}
		scope := "public"
		for _, indicator := range effective {
			if isAdminOnlyReportIndicator(indicator) {
				scope = "admin"
				break
			}
		}
		return effective, scope, nil
	}
	effective := make([]pbshared.SortIndicator, 0, len(requested))
	for _, indicator := range requested {
		if !isAdminOnlyReportIndicator(indicator) {
			effective = append(effective, indicator)
		}
	}
	return effective, "public", nil
}

func isAdminOnlyReportIndicator(indicator pbshared.SortIndicator) bool {
	for _, protected := range adminOnlyCompanyIndicators() {
		if indicator == protected {
			return true
		}
	}
	return false
}

func indicatorsScopeKey(indicators []pbshared.SortIndicator) string {
	if len(indicators) == 0 {
		return "all"
	}

	parts := make([]string, 0, len(indicators))
	for _, indicator := range indicators {
		parts = append(parts, strconv.FormatInt(int64(indicator), 10))
	}

	return strings.Join(parts, ",")
}

func reportScopeHash(regionsScope string, indicatorsScope string) string {
	sum := sha256.Sum256([]byte(regionsScope + "|" + indicatorsScope))
	return hex.EncodeToString(sum[:8])
}

func currentUTCDate() time.Time {
	now := time.Now().UTC()
	return time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
}

func (s *Service) getAllAppearancesForReport(
	ctx context.Context,
	bin string,
	year int32,
	indicators []pbshared.SortIndicator,
) ([]*pb.IndicatorAppearance, error) {
	all := make([]*pb.IndicatorAppearance, 0, reportPageLimit)

	for _, indicator := range indicators {
		for page := int32(1); ; page++ {
			resp, err := s.GetCompanyIndicators(
				ctx,
				&pb.GetCompanyIndicatorsRequest{
					Bin:           bin,
					IndicatorType: &indicator,
					CommonFilters: &pbshared.CommonFilters{Years: []int32{year}},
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
	}

	return all, nil
}

func buildCompanyReportDOCX(
	summaryResp *pb.GetCompanyIndicatorsSummaryResponse,
	appearances []*pb.IndicatorAppearance,
	author string,
	selectedIndicators []pbshared.SortIndicator,
) ([]byte, error) {
	doc, err := godocx.NewDocument()
	if err != nil {
		return nil, fmt.Errorf("create docx document: %w", err)
	}
	defer func() {
		_ = doc.Close()
	}()

	if _, err = doc.AddHeading("Отчет по индикаторам коррупционных рисков", 1); err != nil {
		return nil, fmt.Errorf("add report title: %w", err)
	}

	doc.AddParagraph(fmt.Sprintf("БИН: %s", summaryResp.GetCompany().GetBin()))
	doc.AddParagraph(fmt.Sprintf("Организация: %s", summaryResp.GetCompany().GetFullName()))
	doc.AddParagraph(fmt.Sprintf("Дата формирования: %s", time.Now().Format("2006-01-02 15:04")))
	doc.AddParagraph(fmt.Sprintf("Автор: %s", author))
	doc.AddEmptyParagraph()

	if err = writeSummarySection(doc, summaryResp.GetSummary(), selectedIndicators); err != nil {
		return nil, err
	}

	if err = writeIndicatorSections(doc, appearances); err != nil {
		return nil, err
	}

	var buf bytes.Buffer
	if _, err = doc.WriteTo(&buf); err != nil {
		return nil, fmt.Errorf("write docx output: %w", err)
	}

	return buf.Bytes(), nil
}

func writeSummarySection(
	doc *docx.RootDoc,
	summary *pb.IndicatorSummary,
	selectedIndicators []pbshared.SortIndicator,
) error {
	if _, err := doc.AddHeading("Общая статистика", reportSectionHeadingLevel); err != nil {
		return fmt.Errorf("add summary heading: %w", err)
	}

	table := doc.AddTable()
	table.Style("TableGrid")

	header := table.AddRow()
	headerIndicator := header.AddCell().AddParagraph("")
	headerIndicator.AddText("Индикатор").Bold(true)
	headerCount := header.AddCell().AddParagraph("")
	headerCount.AddText("Количество").Bold(true)

	rows, totalForSelected := buildSummaryRows(summary, selectedIndicators)

	for _, row := range rows {
		tableRow := table.AddRow()
		tableRow.AddCell().AddParagraph(row.name)
		tableRow.AddCell().AddParagraph(strconv.Itoa(int(row.count)))
	}

	totalRow := table.AddRow()
	totalLabel := totalRow.AddCell().AddParagraph("")
	totalLabel.AddText("ИТОГО").Bold(true)
	totalCountValue := strconv.Itoa(int(totalForSelected))
	totalCount := totalRow.AddCell().AddParagraph("")
	totalCount.AddText(totalCountValue).Bold(true)

	doc.AddEmptyParagraph()

	return nil
}

func normalizeRequestedIndicators(requested []pbshared.SortIndicator) []pbshared.SortIndicator {
	allIndicators := reportIndicatorsInOrder()

	if len(requested) == 0 {
		return allIndicators
	}

	if containsSortIndicator(requested, pbshared.SortIndicator_SORT_INDICATOR_ALL) {
		return allIndicators
	}

	allowed := make(map[pbshared.SortIndicator]struct{}, len(requested))
	for _, indicator := range requested {
		if !isReportIndicatorSupported(indicator) {
			continue
		}

		allowed[indicator] = struct{}{}
	}

	if len(allowed) == 0 {
		return allIndicators
	}

	result := make([]pbshared.SortIndicator, 0, len(allowed))
	for _, indicator := range allIndicators {
		if _, ok := allowed[indicator]; ok {
			result = append(result, indicator)
		}
	}

	return result
}

func containsSortIndicator(
	values []pbshared.SortIndicator,
	target pbshared.SortIndicator,
) bool {
	for _, value := range values {
		if value == target {
			return true
		}
	}

	return false
}

func isReportIndicatorSupported(indicator pbshared.SortIndicator) bool {
	label, ok := indicatorSummaryLabels()[indicator]
	return ok && label != ""
}

type reportSummaryRow struct {
	name  string
	count int32
}

func buildSummaryRows(
	summary *pb.IndicatorSummary,
	selectedIndicators []pbshared.SortIndicator,
) ([]reportSummaryRow, int32) {
	rows := make([]reportSummaryRow, 0, len(selectedIndicators))
	var total int32

	for _, indicator := range selectedIndicators {
		row := reportSummaryRow{
			name:  summaryLabel(indicator),
			count: indicatorCountFromSummary(summary, indicator),
		}
		rows = append(rows, row)
		total += row.count
	}

	return rows, total
}

func summaryLabel(indicator pbshared.SortIndicator) string {
	if label, ok := indicatorSummaryLabels()[indicator]; ok && label != "" {
		return label
	}

	return indicatorLabel(indicator)
}

func indicatorCountFromSummary(
	summary *pb.IndicatorSummary,
	indicator pbshared.SortIndicator,
) int32 {
	if summary == nil {
		return 0
	}

	if counter, ok := indicatorSummaryCounters()[indicator]; ok {
		return counter(summary)
	}

	return 0
}

func indicatorSummaryLabels() map[pbshared.SortIndicator]string {
	return map[pbshared.SortIndicator]string{
		pbshared.SortIndicator_SORT_INDICATOR_UNSPECIFIED:                  "",
		pbshared.SortIndicator_SORT_INDICATOR_SUPER_DUMPING:                "Значительная скидка от плановой суммы",
		pbshared.SortIndicator_SORT_INDICATOR_MINIMAL_DUMPING:              "Цена почти без снижения",
		pbshared.SortIndicator_SORT_INDICATOR_CONTRACT_SUM_INCREASE:        "Рост суммы договора после заключения",
		pbshared.SortIndicator_SORT_INDICATOR_CONTRACT_FRAGMENTATION:       "Дробление договоров у одного поставщика",
		pbshared.SortIndicator_SORT_INDICATOR_PARTNERSHIP_INTENSITY:        "Концентрация договоров заказчик–поставщик",
		pbshared.SortIndicator_SORT_INDICATOR_ACCELERATED_PAYMENTS:         "Первый платёж вскоре после заключения",
		pbshared.SortIndicator_SORT_INDICATOR_JOINT_BIDDERS:                "Повторное совместное участие поставщиков",
		pbshared.SortIndicator_SORT_INDICATOR_ANOMALOUS_PRICES:             "Отклонение от медианной цены",
		pbshared.SortIndicator_SORT_INDICATOR_SEASONAL_YEAR_END_SPIKE:      "Концентрация платежей в конце года",
		pbshared.SortIndicator_SORT_INDICATOR_DUPLICATE_PLAN_COSTS:         "Дублирующиеся позиции плана",
		pbshared.SortIndicator_SORT_INDICATOR_UNIT_QUANTITY_ANOMALIES:      "Статистический выброс цены за единицу ТРУ",
		pbshared.SortIndicator_SORT_INDICATOR_DIRECT_AWARD_CONCENTRATION:   "Концентрация прямых закупок у поставщика",
		pbshared.SortIndicator_SORT_INDICATOR_REPEATED_NEED:                "Точное повторение оплаченной потребности",
		pbshared.SortIndicator_SORT_INDICATOR_MULTI_SUPPLIER_FRAGMENTATION: "Краткосрочное дробление потребности",
		pbshared.SortIndicator_SORT_INDICATOR_PAYMENT_WITHOUT_ACT:          "Оплата при отсутствии акта в данных",
		pbshared.SortIndicator_SORT_INDICATOR_SHARED_SUPPLIER_CONTACTS:     "Совпадающие контакты поставщиков",
		pbshared.SortIndicator_SORT_INDICATOR_ANOMALOUS_PREPAYMENT:         "Выброс высокой предоплаты",
		pbshared.SortIndicator_SORT_INDICATOR_ALL:                          "",
	}
}

func indicatorSummaryCounters() map[pbshared.SortIndicator]func(*pb.IndicatorSummary) int32 {
	return map[pbshared.SortIndicator]func(*pb.IndicatorSummary) int32{
		pbshared.SortIndicator_SORT_INDICATOR_UNSPECIFIED:            func(*pb.IndicatorSummary) int32 { return 0 },
		pbshared.SortIndicator_SORT_INDICATOR_SUPER_DUMPING:          func(summary *pb.IndicatorSummary) int32 { return summary.GetDumpingContractsCount() },
		pbshared.SortIndicator_SORT_INDICATOR_MINIMAL_DUMPING:        func(summary *pb.IndicatorSummary) int32 { return summary.GetMinimalDumpingContractsCount() },
		pbshared.SortIndicator_SORT_INDICATOR_CONTRACT_SUM_INCREASE:  func(summary *pb.IndicatorSummary) int32 { return summary.GetContractDiffCount() },
		pbshared.SortIndicator_SORT_INDICATOR_CONTRACT_FRAGMENTATION: func(summary *pb.IndicatorSummary) int32 { return summary.GetContractFragmentationCount() },
		pbshared.SortIndicator_SORT_INDICATOR_PARTNERSHIP_INTENSITY:  func(summary *pb.IndicatorSummary) int32 { return summary.GetCustomerSupplierPairCount() },
		pbshared.SortIndicator_SORT_INDICATOR_ACCELERATED_PAYMENTS:   func(summary *pb.IndicatorSummary) int32 { return summary.GetProblematicContractsCount() },
		pbshared.SortIndicator_SORT_INDICATOR_JOINT_BIDDERS:          func(summary *pb.IndicatorSummary) int32 { return summary.GetFrequentCobiddersCount() },
		pbshared.SortIndicator_SORT_INDICATOR_ANOMALOUS_PRICES:       func(summary *pb.IndicatorSummary) int32 { return summary.GetAnomalousPricesCount() },
		pbshared.SortIndicator_SORT_INDICATOR_SEASONAL_YEAR_END_SPIKE: func(summary *pb.IndicatorSummary) int32 {
			return indicatorStatCount(
				summary,
				pbshared.SortIndicator_SORT_INDICATOR_SEASONAL_YEAR_END_SPIKE,
			)
		},
		pbshared.SortIndicator_SORT_INDICATOR_DUPLICATE_PLAN_COSTS: func(summary *pb.IndicatorSummary) int32 {
			return indicatorStatCount(
				summary,
				pbshared.SortIndicator_SORT_INDICATOR_DUPLICATE_PLAN_COSTS,
			)
		},
		pbshared.SortIndicator_SORT_INDICATOR_UNIT_QUANTITY_ANOMALIES: func(summary *pb.IndicatorSummary) int32 {
			return indicatorStatCount(
				summary,
				pbshared.SortIndicator_SORT_INDICATOR_UNIT_QUANTITY_ANOMALIES,
			)
		},
		pbshared.SortIndicator_SORT_INDICATOR_DIRECT_AWARD_CONCENTRATION: func(summary *pb.IndicatorSummary) int32 {
			return indicatorStatCount(summary, pbshared.SortIndicator_SORT_INDICATOR_DIRECT_AWARD_CONCENTRATION)
		},
		pbshared.SortIndicator_SORT_INDICATOR_REPEATED_NEED: func(summary *pb.IndicatorSummary) int32 {
			return indicatorStatCount(summary, pbshared.SortIndicator_SORT_INDICATOR_REPEATED_NEED)
		},
		pbshared.SortIndicator_SORT_INDICATOR_MULTI_SUPPLIER_FRAGMENTATION: func(summary *pb.IndicatorSummary) int32 {
			return indicatorStatCount(summary, pbshared.SortIndicator_SORT_INDICATOR_MULTI_SUPPLIER_FRAGMENTATION)
		},
		pbshared.SortIndicator_SORT_INDICATOR_PAYMENT_WITHOUT_ACT: func(summary *pb.IndicatorSummary) int32 {
			return indicatorStatCount(summary, pbshared.SortIndicator_SORT_INDICATOR_PAYMENT_WITHOUT_ACT)
		},
		pbshared.SortIndicator_SORT_INDICATOR_SHARED_SUPPLIER_CONTACTS: func(summary *pb.IndicatorSummary) int32 {
			return indicatorStatCount(summary, pbshared.SortIndicator_SORT_INDICATOR_SHARED_SUPPLIER_CONTACTS)
		},
		pbshared.SortIndicator_SORT_INDICATOR_ANOMALOUS_PREPAYMENT: func(summary *pb.IndicatorSummary) int32 {
			return indicatorStatCount(summary, pbshared.SortIndicator_SORT_INDICATOR_ANOMALOUS_PREPAYMENT)
		},
		pbshared.SortIndicator_SORT_INDICATOR_ALL: func(*pb.IndicatorSummary) int32 { return 0 },
	}
}

func indicatorStatCount(
	summary *pb.IndicatorSummary,
	indicator pbshared.SortIndicator,
) int32 {
	for _, stat := range summary.GetIndicatorStats() {
		if stat.GetIndicatorType() == indicator {
			return stat.GetSelectedYearCount()
		}
	}
	return 0
}

func writeIndicatorSections(doc *docx.RootDoc, appearances []*pb.IndicatorAppearance) error {
	if _, err := doc.AddHeading(
		"Детализация по индикаторам",
		reportSectionHeadingLevel,
	); err != nil {
		return fmt.Errorf("add details heading: %w", err)
	}

	if len(appearances) == 0 {
		doc.AddParagraph("По компании не найдено детальных вхождений индикаторов.")
		return nil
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

	for _, key := range keys {
		items := grouped[key]
		sort.Slice(items, func(i, j int) bool {
			return items[i].GetCreatedAt() > items[j].GetCreatedAt()
		})

		if _, err := doc.AddHeading(
			fmt.Sprintf("%s (%d)", indicatorLabel(key), len(items)),
			reportIndicatorHeadingLevel,
		); err != nil {
			return fmt.Errorf("add indicator heading: %w", err)
		}

		for idx := range items {
			doc.AddParagraph(fmt.Sprintf("%d) %s", idx+1, formatAppearanceLine(items[idx])))
		}

		doc.AddEmptyParagraph()
	}

	return nil
}

func indicatorLabel(indicator pbshared.SortIndicator) string {
	switch indicator {
	case pbshared.SortIndicator_SORT_INDICATOR_CONTRACT_SUM_INCREASE:
		return "Рост суммы договора после заключения"
	case pbshared.SortIndicator_SORT_INDICATOR_PARTNERSHIP_INTENSITY:
		return "Концентрация договоров заказчик–поставщик"
	case pbshared.SortIndicator_SORT_INDICATOR_ACCELERATED_PAYMENTS:
		return "Первый платёж вскоре после заключения"
	case pbshared.SortIndicator_SORT_INDICATOR_SUPER_DUMPING:
		return "Значительная скидка от плановой суммы"
	case pbshared.SortIndicator_SORT_INDICATOR_MINIMAL_DUMPING:
		return "Цена почти без снижения"
	case pbshared.SortIndicator_SORT_INDICATOR_JOINT_BIDDERS:
		return "Повторное совместное участие поставщиков"
	case pbshared.SortIndicator_SORT_INDICATOR_ANOMALOUS_PRICES:
		return "Отклонение от медианной цены"
	case pbshared.SortIndicator_SORT_INDICATOR_CONTRACT_FRAGMENTATION:
		return "Дробление договоров у одного поставщика"
	case pbshared.SortIndicator_SORT_INDICATOR_SEASONAL_YEAR_END_SPIKE:
		return "Концентрация платежей в конце года"
	case pbshared.SortIndicator_SORT_INDICATOR_DUPLICATE_PLAN_COSTS:
		return "Дублирующиеся позиции плана"
	case pbshared.SortIndicator_SORT_INDICATOR_UNIT_QUANTITY_ANOMALIES:
		return "Статистический выброс цены за единицу ТРУ"
	case pbshared.SortIndicator_SORT_INDICATOR_DIRECT_AWARD_CONCENTRATION:
		return "Концентрация прямых закупок у поставщика"
	case pbshared.SortIndicator_SORT_INDICATOR_REPEATED_NEED:
		return "Точное повторение оплаченной потребности"
	case pbshared.SortIndicator_SORT_INDICATOR_MULTI_SUPPLIER_FRAGMENTATION:
		return "Краткосрочное дробление потребности"
	case pbshared.SortIndicator_SORT_INDICATOR_PAYMENT_WITHOUT_ACT:
		return "Оплата при отсутствии акта в данных"
	case pbshared.SortIndicator_SORT_INDICATOR_SHARED_SUPPLIER_CONTACTS:
		return "Совпадающие контакты поставщиков"
	case pbshared.SortIndicator_SORT_INDICATOR_ANOMALOUS_PREPAYMENT:
		return "Выброс высокой предоплаты"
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
