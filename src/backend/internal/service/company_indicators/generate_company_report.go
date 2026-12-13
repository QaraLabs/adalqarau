package companyindicators

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"

	"golang.org/x/sync/errgroup"

	"github.com/QaraLabs/adalqarau/src/backend/internal/authctx"
	"github.com/QaraLabs/adalqarau/src/backend/internal/infrastructure/logging"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/apperror"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/company"
	companyindicatorsmodel "github.com/QaraLabs/adalqarau/src/backend/internal/model/company_indicators"
)

const (
	reportPageLimit       = int32(200)
	reportContentTypeDOCX = "application/vnd.openxmlformats-officedocument.wordprocessingml.document"
)

type GenerateReportCommand struct {
	BIN        string
	Year       int32
	Indicators []companyindicatorsmodel.IndicatorType
}

type GenerateReportResult struct {
	URL string
}

type CompanyReportDocument struct {
	Year        int32
	Company     *company.Company
	Summary     *companyindicatorsmodel.IndicatorSummary
	Appearances []companyindicatorsmodel.IndicatorAppearance
	Author      string
	Indicators  []companyindicatorsmodel.IndicatorType
	GeneratedAt time.Time
}

type companyReportPlan struct {
	bin                string
	year               int32
	selectedIndicators []companyindicatorsmodel.IndicatorType
	author             string
	reportDate         time.Time
	regionsScope       string
	indicatorsScope    string
	bucket             string
}

func (s *Service) GenerateCompanyReport(ctx context.Context, command GenerateReportCommand) (*GenerateReportResult, error) {
	plan, err := s.normalizeCompanyReportCommand(ctx, command)
	if err != nil {
		return nil, err
	}
	cachedURL, found, err := s.tryGetCachedCompanyReport(
		ctx, plan.bin, plan.author, plan.reportDate, plan.regionsScope, plan.indicatorsScope, plan.bucket,
	)
	if err != nil {
		return nil, fmt.Errorf("read cached company report: %w", err)
	}
	if found {
		return &GenerateReportResult{URL: cachedURL}, nil
	}
	reportURL, err := s.generateAndStoreCompanyReport(ctx, plan)
	if err != nil {
		return nil, err
	}
	s.notifyCompanyReportGenerated(ctx, plan.author, plan.bin, reportURL)
	return &GenerateReportResult{URL: reportURL}, nil
}

func (s *Service) normalizeCompanyReportCommand(ctx context.Context, command GenerateReportCommand) (companyReportPlan, error) {
	if s.reportStorage == nil {
		return companyReportPlan{}, apperror.Internal(nil, apperror.ReasonReportStorageUnavailable)
	}
	bin := strings.TrimSpace(command.BIN)
	if bin == "" {
		return companyReportPlan{}, apperror.BadRequest(nil, apperror.ReasonCompanyBINRequired)
	}
	if command.Year <= 0 {
		return companyReportPlan{}, apperror.BadRequest(nil, apperror.ReasonReportYearRequired)
	}
	normalizedIndicators, err := normalizeRequestedIndicators(command.Indicators)
	if err != nil {
		return companyReportPlan{}, err
	}
	selectedIndicators, accessScope, err := s.effectiveReportIndicators(ctx, normalizedIndicators)
	if err != nil {
		return companyReportPlan{}, fmt.Errorf("indicator access: %w", err)
	}
	if len(selectedIndicators) == 0 {
		return companyReportPlan{}, apperror.AccessDenied(nil, apperror.ReasonReportIndicatorsUnavailable)
	}
	if _, ok := authctx.GetRegions(ctx); !ok {
		return companyReportPlan{}, apperror.AccessDenied(nil, apperror.ReasonAuthenticationRequired)
	}
	author, regionsScope := reportRequestContext(ctx)
	return companyReportPlan{
		bin: bin, year: command.Year, selectedIndicators: selectedIndicators,
		author: author, reportDate: currentUTCDate(), regionsScope: regionsScope,
		indicatorsScope: fmt.Sprintf("%d:%s:%s", command.Year, accessScope, indicatorsScopeKey(selectedIndicators)),
		bucket:          s.reportStorage.GetBucket(),
	}, nil
}

func (s *Service) generateAndStoreCompanyReport(ctx context.Context, plan companyReportPlan) (string, error) {
	if s.reportRenderer == nil {
		return "", apperror.Internal(nil, apperror.ReasonReportRendererUnavailable)
	}
	summaryResp, err := s.GetCompanyIndicatorsSummary(ctx, GetCompanyIndicatorsSummaryRequest{BIN: plan.bin, Year: plan.year})
	if err != nil {
		return "", fmt.Errorf("get company indicators summary: %w", err)
	}
	appearances, err := s.getAllAppearancesForReport(ctx, plan.bin, plan.year, plan.selectedIndicators, summaryResp.Summary)
	if err != nil {
		return "", fmt.Errorf("get report appearances: %w", err)
	}
	createdAt := time.Now().UTC()
	reportBytes, err := s.reportRenderer.RenderCompanyReport(CompanyReportDocument{
		Company: summaryResp.Company, Summary: summaryResp.Summary, Appearances: appearances,
		Year: plan.year, Author: plan.author, Indicators: plan.selectedIndicators, GeneratedAt: createdAt,
	})
	if err != nil {
		return "", apperror.Internal(err, apperror.ReasonReportRenderingFailed)
	}
	dateKey := plan.reportDate.Format("20060102")
	key := fmt.Sprintf(
		"reports/company/%s/%s/company_report_%s_%s_%s_%d.docx",
		plan.bin, dateKey, plan.bin, dateKey,
		reportScopeHash(plan.regionsScope, plan.indicatorsScope), createdAt.Unix(),
	)
	if _, err = s.reportStorage.UploadFile(ctx, plan.bucket, key, reportBytes, reportContentTypeDOCX); err != nil {
		return "", apperror.Internal(err, apperror.ReasonReportStorageFailed)
	}
	if err = s.saveCompanyReportCache(
		ctx, plan.bin, plan.reportDate, plan.regionsScope, plan.indicatorsScope,
		plan.bucket, key, plan.author,
	); err != nil {
		return "", err
	}
	reportURL, err := s.reportStorage.PresignFileDownload(ctx, plan.bucket, key, CompanyReportDownloadURLTTL)
	if err != nil {
		return "", apperror.Internal(err, apperror.ReasonReportLinkFailed)
	}
	return reportURL, nil
}

func (s *Service) tryGetCachedCompanyReport(
	ctx context.Context,
	bin, author string,
	reportDate time.Time,
	regionsScope, indicatorsScope, defaultBucket string,
) (string, bool, error) {
	if s.reportCacheRepo == nil {
		return "", false, nil
	}
	cachedBucket, cachedObjectKey, cachedCreatedAt, cacheErr := s.reportCacheRepo.GetDailyCompanyReport(
		ctx, bin, reportDate, regionsScope, indicatorsScope,
	)
	if cacheErr != nil {
		s.logger.WarnContext(ctx, "Failed to read cached company report, generating a new one", logging.WithError(cacheErr), logging.WithSafeString("bin", bin))
		return "", false, nil
	}
	if strings.TrimSpace(cachedObjectKey) == "" {
		return "", false, nil
	}
	bucket := defaultBucket
	if strings.TrimSpace(cachedBucket) != "" {
		bucket = cachedBucket
	}
	exists, existsErr := s.reportStorage.FileExists(ctx, bucket, cachedObjectKey)
	if existsErr != nil {
		s.logger.WarnContext(ctx, "Failed to check cached company report existence, generating a new one", logging.WithError(existsErr), logging.WithSafeString("bin", bin))
		return "", false, nil
	}
	if !exists {
		s.logger.WarnContext(ctx, "Cached company report missing in storage, generating a new one", logging.WithSafeString("bin", bin))
		return "", false, nil
	}
	expires := min(time.Until(cachedCreatedAt.Add(CompanyReportDownloadURLTTL)), CompanyReportDownloadURLTTL)
	if expires <= 0 {
		return "", false, nil
	}
	if err := s.reportCacheRepo.AddCompanyReportRequester(ctx, bucket, cachedObjectKey, author); err != nil {
		return "", false, fmt.Errorf("record cached report requester: %w", err)
	}
	url, err := s.reportStorage.PresignFileDownload(ctx, bucket, cachedObjectKey, expires)
	if err != nil {
		return "", false, apperror.Internal(err, apperror.ReasonCachedReportLinkFailed)
	}
	s.notifyCompanyReportGenerated(ctx, author, bin, url)
	return url, true, nil
}

func (s *Service) saveCompanyReportCache(
	ctx context.Context,
	bin string,
	reportDate time.Time,
	regionsScope, indicatorsScope, bucket, objectKey, author string,
) error {
	if s.reportCacheRepo == nil {
		return nil
	}
	if err := s.reportCacheRepo.UpsertDailyCompanyReport(
		ctx, bin, reportDate, regionsScope, indicatorsScope, bucket, objectKey, author,
	); err != nil {
		return fmt.Errorf("save company report cache: %w", err)
	}
	return s.reportCacheRepo.AddCompanyReportRequester(ctx, bucket, objectKey, author)
}

func (s *Service) notifyCompanyReportGenerated(ctx context.Context, author, bin, url string) {
	if err := s.reportNotifier.NotifyCompanyReportGenerated(ctx, author, bin, url); err != nil {
		s.logger.ErrorContext(ctx, "Failed to send telegram notification for company report generation", logging.WithError(err), logging.WithSafeString("bin", bin))
	}
}

func reportRequestContext(ctx context.Context) (string, string) {
	author := "system"
	var regionsScope string
	if info, err := authctx.GetContextInfo(ctx); err == nil && info != nil {
		if strings.TrimSpace(info.Username) != "" {
			author = info.Username
		}
		regionsScope = regionsScopeKey(info.Regions.ToInt32s())
	} else if regions, ok := authctx.GetRegions(ctx); ok {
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
	slices.Sort(sortedRegions)
	parts := make([]string, 0, len(sortedRegions))
	for _, regionID := range sortedRegions {
		parts = append(parts, strconv.FormatInt(int64(regionID), 10))
	}
	return strings.Join(parts, ",")
}

func (s *Service) effectiveReportIndicators(
	_ context.Context,
	requested []companyindicatorsmodel.IndicatorType,
) ([]companyindicatorsmodel.IndicatorType, string, error) {
	return requested, "public", nil
}

func indicatorsScopeKey(indicators []companyindicatorsmodel.IndicatorType) string {
	if len(indicators) == 0 {
		return "all"
	}
	parts := make([]string, 0, len(indicators))
	for _, indicator := range indicators {
		parts = append(parts, strconv.Itoa(indicatorScopeID(indicator)))
	}
	return strings.Join(parts, ",")
}

// indicatorScopeID preserves the existing persisted cache-key format while
// keeping the use case independent of the protobuf enum that originally
// supplied these numeric values.
func indicatorScopeID(indicator companyindicatorsmodel.IndicatorType) int {
	switch indicator {
	case companyindicatorsmodel.IndicatorContractSumIncrease:
		return 1
	case companyindicatorsmodel.IndicatorPartnershipIntensity:
		return 2
	case companyindicatorsmodel.IndicatorAcceleratedPayments:
		return 3
	case companyindicatorsmodel.IndicatorSuperDumping:
		return 4
	case companyindicatorsmodel.IndicatorMinimalDumping:
		return 5
	case companyindicatorsmodel.IndicatorJointBidders:
		return 6
	case companyindicatorsmodel.IndicatorAnomalousPrices:
		return 7
	case companyindicatorsmodel.IndicatorContractFragmentation:
		return 8
	case companyindicatorsmodel.IndicatorSeasonalYearEndSpike:
		return 9
	case companyindicatorsmodel.IndicatorDuplicatePlanCosts:
		return 10
	case companyindicatorsmodel.IndicatorUnitQuantityAnomalies:
		return 11
	case companyindicatorsmodel.IndicatorDirectAwardConcentration:
		return 15
	case companyindicatorsmodel.IndicatorRepeatedNeed:
		return 16
	case companyindicatorsmodel.IndicatorMultiSupplierFragmentation:
		return 17
	case companyindicatorsmodel.IndicatorPaymentWithoutAct:
		return 18
	case companyindicatorsmodel.IndicatorSharedSupplierContacts:
		return 19
	case companyindicatorsmodel.IndicatorAll:
		return 99
	default:
		return 0
	}
}

func reportScopeHash(regionsScope, indicatorsScope string) string {
	sum := sha256.Sum256([]byte(regionsScope + "|" + indicatorsScope))
	return hex.EncodeToString(sum[:8])
}

func currentUTCDate() time.Time {
	now := time.Now().UTC()
	return time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
}

func reportIndicatorsInOrder() []companyindicatorsmodel.IndicatorType {
	return []companyindicatorsmodel.IndicatorType{
		companyindicatorsmodel.IndicatorSuperDumping,
		companyindicatorsmodel.IndicatorMinimalDumping,
		companyindicatorsmodel.IndicatorContractSumIncrease,
		companyindicatorsmodel.IndicatorContractFragmentation,
		companyindicatorsmodel.IndicatorPartnershipIntensity,
		companyindicatorsmodel.IndicatorAcceleratedPayments,
		companyindicatorsmodel.IndicatorJointBidders,
		companyindicatorsmodel.IndicatorAnomalousPrices,
		companyindicatorsmodel.IndicatorSeasonalYearEndSpike,
		companyindicatorsmodel.IndicatorDuplicatePlanCosts,
		companyindicatorsmodel.IndicatorUnitQuantityAnomalies,
		companyindicatorsmodel.IndicatorDirectAwardConcentration,
		companyindicatorsmodel.IndicatorRepeatedNeed,
		companyindicatorsmodel.IndicatorMultiSupplierFragmentation,
		companyindicatorsmodel.IndicatorPaymentWithoutAct,
		companyindicatorsmodel.IndicatorSharedSupplierContacts,
	}
}

func normalizeRequestedIndicators(requested []companyindicatorsmodel.IndicatorType) ([]companyindicatorsmodel.IndicatorType, error) {
	allIndicators := reportIndicatorsInOrder()
	if len(requested) == 0 {
		return allIndicators, nil
	}
	allowed := make(map[companyindicatorsmodel.IndicatorType]struct{}, len(requested))
	for _, indicator := range requested {
		if indicator == companyindicatorsmodel.IndicatorAll {
			continue
		}
		if indicator == companyindicatorsmodel.IndicatorUnspecified || !slices.Contains(allIndicators, indicator) {
			return nil, apperror.BadRequest(nil, apperror.ReasonInvalidIndicator)
		}
		allowed[indicator] = struct{}{}
	}
	if slices.Contains(requested, companyindicatorsmodel.IndicatorAll) {
		return allIndicators, nil
	}
	result := make([]companyindicatorsmodel.IndicatorType, 0, len(allowed))
	for _, indicator := range allIndicators {
		if _, ok := allowed[indicator]; ok {
			result = append(result, indicator)
		}
	}
	return result, nil
}

func (s *Service) getAllAppearancesForReport(
	ctx context.Context,
	bin string,
	year int32,
	indicators []companyindicatorsmodel.IndicatorType,
	summary *companyindicatorsmodel.IndicatorSummary,
) ([]companyindicatorsmodel.IndicatorAppearance, error) {
	perIndicator := make([][]companyindicatorsmodel.IndicatorAppearance, len(indicators))
	g, gctx := errgroup.WithContext(ctx)
	g.SetLimit(4)
	for idx, indicator := range indicators {
		indicatorType := indicator
		totalCount := int32(-1)
		if summary != nil {
			totalCount = s.calculateTotalCount(summary, &indicatorType)
			if totalCount <= 0 {
				continue
			}
		}
		g.Go(func() error {
			var rows []companyindicatorsmodel.IndicatorAppearance
			for page := int32(1); ; page++ {
				batch, err := s.repo.GetCompanyIndicators(
					gctx,
					bin,
					year,
					&indicatorType,
					uint64(reportPageLimit),
					uint64((page-1)*reportPageLimit),
				)
				if err != nil {
					return apperror.Internal(err, apperror.ReasonCompanyAppearancesFailed)
				}
				rows = append(rows, batch...)
				if totalCount >= 0 {
					totalPages := max((totalCount+reportPageLimit-1)/reportPageLimit, 1)
					if page >= totalPages || len(batch) == 0 {
						break
					}
				} else if len(batch) < int(reportPageLimit) {
					break
				}
			}
			perIndicator[idx] = rows
			return nil
		})
	}
	if err := g.Wait(); err != nil {
		return nil, err
	}
	totalLen := 0
	for _, rows := range perIndicator {
		totalLen += len(rows)
	}
	all := make([]companyindicatorsmodel.IndicatorAppearance, 0, totalLen)
	for _, rows := range perIndicator {
		all = append(all, rows...)
	}
	if len(all) == 0 {
		return all, nil
	}
	return s.enrichAppearancesWithCounterparties(ctx, all)
}
