package companyindicators

import (
	"strings"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/internal/app/protomapping"

	companyindicatorsmodel "github.com/QaraLabs/adalqarau/src/backend/internal/model/company_indicators"
	rnumodel "github.com/QaraLabs/adalqarau/src/backend/internal/model/rnu"
	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/company_indicators/v1"
	pbshared "github.com/QaraLabs/adalqarau/src/backend/internal/pb/shared/v1"
	companyindicatorsservice "github.com/QaraLabs/adalqarau/src/backend/internal/service/company_indicators"
)

func firstYear(years []int32) int32 {
	if len(years) == 0 {
		return 0
	}
	return years[0]
}

func toDomainSearchIndicators(values []pbshared.SortIndicator) []companyindicatorsmodel.IndicatorType {
	if len(values) == 0 {
		return nil
	}
	result := make([]companyindicatorsmodel.IndicatorType, 0, len(values))
	for _, value := range values {
		indicator, supported := toDomainIndicatorType(value)
		if !supported {
			// Preserve legacy semantics: a non-empty list containing only unknown
			// values still excludes every supported indicator.
			indicator = companyindicatorsmodel.IndicatorUnspecified
		}
		result = append(result, indicator)
	}
	return result
}

func toDomainCompanySearchSort(value *pbshared.SortCriteria) companyindicatorsmodel.CompanySearchSort {
	if value.GetSortField() == "risk_score" {
		return companyindicatorsmodel.CompanySearchSortRiskScore
	}
	return companyindicatorsmodel.CompanySearchSortTotalIndicators
}

func toProtoSearchCompaniesResult(result *companyindicatorsmodel.SearchCompaniesResult) *pb.SearchCompaniesResponse {
	companies := make([]*pb.CompanyWithIndicators, 0, len(result.Companies))
	for _, item := range result.Companies {
		companies = append(companies, &pb.CompanyWithIndicators{
			Company: &pb.CompanyInfo{
				Bin: item.BIN, Name: item.NameRu, FullName: item.FullNameRu,
				NameKk: item.NameKk, FullNameKk: item.FullNameKk, Pid: item.PID,
				RiskScore: item.RiskScore, RiskLevel: toProtoRiskLevel(item.RiskLevel),
			},
			TotalIndicatorCount: item.TotalCount,
			IndicatorCounts: toProtoIndicatorCounts(companyindicatorsmodel.IndicatorCounts{
				ContractSumIncrease: item.ContractSumIncrease, PartnershipIntensity: item.PartnershipIntensity,
				AcceleratedPayments: item.AcceleratedPayments, SuperDumping: item.SuperDumping,
				MinimalDumping: item.MinimalDumping, JointBidders: item.JointBidders,
				AnomalousPrices: item.AnomalousPrices, ContractFragmentation: item.ContractFragmentation,
				SeasonalYearEndSpike: item.SeasonalYearEndSpike, DuplicatePlanCosts: item.DuplicatePlanCosts,
				UnitQuantityAnomalies: item.UnitQuantityAnomalies, DirectAwardConcentration: item.DirectAwardConcentration,
				RepeatedNeed: item.RepeatedNeed, MultiSupplierFragmentation: item.MultiSupplierFragmentation,
				PaymentWithoutAct: item.PaymentWithoutAct, SharedSupplierContacts: item.SharedSupplierContacts,
				AnomalousPrepayment: item.AnomalousPrepayment,
			}),
		})
	}
	return &pb.SearchCompaniesResponse{
		Companies: companies,
		Page: &pbshared.PageDescriptor{
			CurrentPage: result.Page, TotalPages: result.TotalPages,
			TotalCount: result.TotalCount, CurrentLimit: result.Limit,
		},
		LastUpdated: protomapping.ToProtoTimestamp(result.LastUpdated),
	}
}

func toProtoUserReports(items []companyindicatorsmodel.UserReportResult) *pb.ListMyCompanyReportsResponse {
	reports := make([]*pb.MyCompanyReport, 0, len(items))
	for _, item := range items {
		reports = append(reports, &pb.MyCompanyReport{
			Id: item.ID, Bin: item.BIN, ReportDate: protomapping.ToProtoTimestamp(&item.ReportDate),
			IndicatorsScope: item.IndicatorsScope, Url: item.URL,
			CreatedAt: protomapping.ToProtoTimestamp(&item.CreatedAt), CompanyName: item.CompanyName,
			IndicatorCounts: toProtoIndicatorCounts(item.IndicatorCounts),
		})
	}
	return &pb.ListMyCompanyReportsResponse{Reports: reports}
}

func toProtoIndicatorCounts(value companyindicatorsmodel.IndicatorCounts) *pb.IndicatorCounts {
	return &pb.IndicatorCounts{
		ContractSumIncrease: value.ContractSumIncrease, PartnershipIntensity: value.PartnershipIntensity,
		AcceleratedPayments: value.AcceleratedPayments, SuperDumping: value.SuperDumping,
		MinimalDumping: value.MinimalDumping, JointBidders: value.JointBidders,
		AnomalousPrices: value.AnomalousPrices, ContractFragmentation: value.ContractFragmentation,
		SeasonalYearEndSpike: value.SeasonalYearEndSpike, DuplicatePlanCosts: value.DuplicatePlanCosts,
		UnitQuantityAnomalies: value.UnitQuantityAnomalies, DirectAwardConcentration: value.DirectAwardConcentration,
		RepeatedNeed: value.RepeatedNeed, MultiSupplierFragmentation: value.MultiSupplierFragmentation,
		PaymentWithoutAct: value.PaymentWithoutAct, SharedSupplierContacts: value.SharedSupplierContacts,
		AnomalousPrepayment: value.AnomalousPrepayment,
	}
}

func toDomainIndicatorType(
	value pbshared.SortIndicator,
) (companyindicatorsmodel.IndicatorType, bool) {
	switch value {
	case pbshared.SortIndicator_SORT_INDICATOR_UNSPECIFIED:
		return companyindicatorsmodel.IndicatorUnspecified, true
	case pbshared.SortIndicator_SORT_INDICATOR_ALL:
		return companyindicatorsmodel.IndicatorAll, true
	case pbshared.SortIndicator_SORT_INDICATOR_SUPER_DUMPING:
		return companyindicatorsmodel.IndicatorSuperDumping, true
	case pbshared.SortIndicator_SORT_INDICATOR_MINIMAL_DUMPING:
		return companyindicatorsmodel.IndicatorMinimalDumping, true
	case pbshared.SortIndicator_SORT_INDICATOR_CONTRACT_SUM_INCREASE:
		return companyindicatorsmodel.IndicatorContractSumIncrease, true
	case pbshared.SortIndicator_SORT_INDICATOR_CONTRACT_FRAGMENTATION:
		return companyindicatorsmodel.IndicatorContractFragmentation, true
	case pbshared.SortIndicator_SORT_INDICATOR_PARTNERSHIP_INTENSITY:
		return companyindicatorsmodel.IndicatorPartnershipIntensity, true
	case pbshared.SortIndicator_SORT_INDICATOR_ACCELERATED_PAYMENTS:
		return companyindicatorsmodel.IndicatorAcceleratedPayments, true
	case pbshared.SortIndicator_SORT_INDICATOR_JOINT_BIDDERS:
		return companyindicatorsmodel.IndicatorJointBidders, true
	case pbshared.SortIndicator_SORT_INDICATOR_ANOMALOUS_PRICES:
		return companyindicatorsmodel.IndicatorAnomalousPrices, true
	case pbshared.SortIndicator_SORT_INDICATOR_SEASONAL_YEAR_END_SPIKE:
		return companyindicatorsmodel.IndicatorSeasonalYearEndSpike, true
	case pbshared.SortIndicator_SORT_INDICATOR_DUPLICATE_PLAN_COSTS:
		return companyindicatorsmodel.IndicatorDuplicatePlanCosts, true
	case pbshared.SortIndicator_SORT_INDICATOR_UNIT_QUANTITY_ANOMALIES:
		return companyindicatorsmodel.IndicatorUnitQuantityAnomalies, true
	case pbshared.SortIndicator_SORT_INDICATOR_DIRECT_AWARD_CONCENTRATION:
		return companyindicatorsmodel.IndicatorDirectAwardConcentration, true
	case pbshared.SortIndicator_SORT_INDICATOR_REPEATED_NEED:
		return companyindicatorsmodel.IndicatorRepeatedNeed, true
	case pbshared.SortIndicator_SORT_INDICATOR_MULTI_SUPPLIER_FRAGMENTATION:
		return companyindicatorsmodel.IndicatorMultiSupplierFragmentation, true
	case pbshared.SortIndicator_SORT_INDICATOR_PAYMENT_WITHOUT_ACT:
		return companyindicatorsmodel.IndicatorPaymentWithoutAct, true
	case pbshared.SortIndicator_SORT_INDICATOR_SHARED_SUPPLIER_CONTACTS:
		return companyindicatorsmodel.IndicatorSharedSupplierContacts, true
	case pbshared.SortIndicator_SORT_INDICATOR_ANOMALOUS_PREPAYMENT:
		return companyindicatorsmodel.IndicatorAnomalousPrepayment, true
	default:
		return companyindicatorsmodel.IndicatorUnspecified, false
	}
}

func toProtoIndicatorType(value companyindicatorsmodel.IndicatorType) pbshared.SortIndicator {
	switch value {
	case companyindicatorsmodel.IndicatorAll:
		return pbshared.SortIndicator_SORT_INDICATOR_ALL
	case companyindicatorsmodel.IndicatorSuperDumping:
		return pbshared.SortIndicator_SORT_INDICATOR_SUPER_DUMPING
	case companyindicatorsmodel.IndicatorMinimalDumping:
		return pbshared.SortIndicator_SORT_INDICATOR_MINIMAL_DUMPING
	case companyindicatorsmodel.IndicatorContractSumIncrease:
		return pbshared.SortIndicator_SORT_INDICATOR_CONTRACT_SUM_INCREASE
	case companyindicatorsmodel.IndicatorContractFragmentation:
		return pbshared.SortIndicator_SORT_INDICATOR_CONTRACT_FRAGMENTATION
	case companyindicatorsmodel.IndicatorPartnershipIntensity:
		return pbshared.SortIndicator_SORT_INDICATOR_PARTNERSHIP_INTENSITY
	case companyindicatorsmodel.IndicatorAcceleratedPayments:
		return pbshared.SortIndicator_SORT_INDICATOR_ACCELERATED_PAYMENTS
	case companyindicatorsmodel.IndicatorJointBidders:
		return pbshared.SortIndicator_SORT_INDICATOR_JOINT_BIDDERS
	case companyindicatorsmodel.IndicatorAnomalousPrices:
		return pbshared.SortIndicator_SORT_INDICATOR_ANOMALOUS_PRICES
	case companyindicatorsmodel.IndicatorSeasonalYearEndSpike:
		return pbshared.SortIndicator_SORT_INDICATOR_SEASONAL_YEAR_END_SPIKE
	case companyindicatorsmodel.IndicatorDuplicatePlanCosts:
		return pbshared.SortIndicator_SORT_INDICATOR_DUPLICATE_PLAN_COSTS
	case companyindicatorsmodel.IndicatorUnitQuantityAnomalies:
		return pbshared.SortIndicator_SORT_INDICATOR_UNIT_QUANTITY_ANOMALIES
	case companyindicatorsmodel.IndicatorDirectAwardConcentration:
		return pbshared.SortIndicator_SORT_INDICATOR_DIRECT_AWARD_CONCENTRATION
	case companyindicatorsmodel.IndicatorRepeatedNeed:
		return pbshared.SortIndicator_SORT_INDICATOR_REPEATED_NEED
	case companyindicatorsmodel.IndicatorMultiSupplierFragmentation:
		return pbshared.SortIndicator_SORT_INDICATOR_MULTI_SUPPLIER_FRAGMENTATION
	case companyindicatorsmodel.IndicatorPaymentWithoutAct:
		return pbshared.SortIndicator_SORT_INDICATOR_PAYMENT_WITHOUT_ACT
	case companyindicatorsmodel.IndicatorSharedSupplierContacts:
		return pbshared.SortIndicator_SORT_INDICATOR_SHARED_SUPPLIER_CONTACTS
	case companyindicatorsmodel.IndicatorAnomalousPrepayment:
		return pbshared.SortIndicator_SORT_INDICATOR_ANOMALOUS_PREPAYMENT
	default:
		return pbshared.SortIndicator_SORT_INDICATOR_UNSPECIFIED
	}
}

func toProtoCompanyRole(role companyindicatorsmodel.CompanyRole) pb.CompanyRole {
	switch role {
	case companyindicatorsmodel.CompanyRoleCustomer:
		return pb.CompanyRole_COMPANY_ROLE_CUSTOMER
	case companyindicatorsmodel.CompanyRoleSupplier:
		return pb.CompanyRole_COMPANY_ROLE_SUPPLIER
	case companyindicatorsmodel.CompanyRoleTenderParticipant:
		return pb.CompanyRole_COMPANY_ROLE_TENDER_PARTICIPANT
	default:
		return pb.CompanyRole_COMPANY_ROLE_UNSPECIFIED
	}
}

func toProtoCompanyIndicatorsResult(result *companyindicatorsservice.GetCompanyIndicatorsResult) *pb.GetCompanyIndicatorsResponse {
	appearances := make([]*pb.IndicatorAppearance, 0, len(result.Appearances))
	for _, appearance := range result.Appearances {
		appearances = append(appearances, toProtoIndicatorAppearance(appearance))
	}
	return &pb.GetCompanyIndicatorsResponse{
		Company: &pb.CompanyInfo{
			Bin: result.Company.BIN, Name: result.Company.NameRu,
			FullName: result.Company.FullNameRu, Pid: result.Company.PID,
			NameKk: result.Company.NameKk, FullNameKk: result.Company.FullNameKk,
			CountryCode: result.Company.CountryCode, RegistrationYear: int32(result.Company.Year),
			IsCustomer: result.Company.Customer != 0, IsSupplier: result.Company.Supplier != 0,
		},
		Appearances: appearances,
		Page: &pbshared.PageDescriptor{
			CurrentPage: result.Page.CurrentPage, TotalPages: result.Page.TotalPages,
			TotalCount: result.Page.TotalCount, CurrentLimit: result.Page.CurrentLimit,
		},
		LastUpdated: protomapping.ToProtoTimestamp(result.LastUpdated),
	}
}

func toProtoIndicatorAppearance(appearance companyindicatorsmodel.IndicatorAppearance) *pb.IndicatorAppearance {
	return &pb.IndicatorAppearance{
		Id: appearance.ID, IndicatorType: toProtoIndicatorType(appearance.IndicatorType),
		Role:         toProtoCompanyRole(appearance.Role),
		Counterparty: &pb.Counterparty{Bin: appearance.CounterpartyBIN, Name: appearance.CounterpartyName},
		Year:         appearance.Year, Details: toProtoIndicatorDetails(appearance.Details),
		CreatedAt: appearance.CreatedAt,
	}
}

func toProtoIndicatorDetails(value companyindicatorsmodel.IndicatorDetails) *pb.IndicatorDetails {
	details := &pb.IndicatorDetails{}
	switch item := value.(type) {
	case companyindicatorsmodel.DumpingContractAppearance:
		details.DumpingContract = &pb.DumpingContractDetails{DumpingPercentage: item.DumpingPercentage, TotalPlannedSum: item.TotalPlannedSum, TotalContractSum: item.TotalContractSum, FaktTradeMethod: item.FaktTradeMethod}
	case companyindicatorsmodel.ContractDiffAppearance:
		details.ContractDiff = &pb.ContractDiffDetails{ContractSumDiffPercent: item.ContractSumDiffPercent, ContractCount: item.ContractCount, FaktTradeMethod: item.FaktTradeMethod}
	case companyindicatorsmodel.ContractFragmentationAppearance:
		details.ContractFragmentation = &pb.ContractFragmentationDetails{RefEnstruCode: item.RefEnstruCode, FaktTradeMethod: item.FaktTradeMethod, MonthStart: item.MonthStart, MonthEnd: item.MonthEnd, TotalSum: item.TotalSum, AvgMonthSum: item.AvgMonthSum, MonthsCount: item.MonthsCount, ContractCount: item.ContractCount}
	case companyindicatorsmodel.CustomerSupplierPairAppearance:
		details.CustomerSupplierPair = &pb.CustomerSupplierPairDetails{Count: item.Count, CustomerPercentage: item.CustomerPercentage, SupplierPercentage: item.SupplierPercentage}
	case companyindicatorsmodel.ProblematicContractAppearance:
		details.ProblematicContract = &pb.ProblematicContractDetails{ContractNumberSys: item.ContractNumberSys, Crdate: item.Crdate, PayDate: item.PayDate, ActTypes: item.ActTypes, PaySum: item.PaySum, FaktTradeMethod: item.FaktTradeMethod}
	case companyindicatorsmodel.FrequentCobiddersAppearance:
		details.FrequentCobidders = &pb.FrequentCobiddersDetails{JointTenderCount: item.JointTenderCount, ParticipantTotal: item.ParticipantTotal, ParticipantPercentage: item.ParticipantPercentage, CounterpartyPercentage: item.CounterpartyPercentage, MaxPercentage: item.MaxPercentage}
	case companyindicatorsmodel.AnomalousPricesAppearance:
		details.AnomalousPrices = &pb.AnomalousPricesDetails{ContractId: item.ContractID, RefEnstruCode: item.RefEnstruCode, ActualPrice: item.ActualPrice, EnstruDeviationPercentage: item.EnstruDeviationPct, GoszakupDeviationPercentage: item.GoszakupDeviationPct}
	}
	return details
}

func toProtoCompanyIndicatorsSummaryResult(result *companyindicatorsservice.GetCompanyIndicatorsSummaryResult) *pb.GetCompanyIndicatorsSummaryResponse {
	rnuEntries := make([]*pb.RnuEntry, 0, len(result.RNUEntries))
	for _, entry := range result.RNUEntries {
		status := pb.RnuStatus_RNU_STATUS_ACTIVE
		if entry.Status(time.Now()) == rnumodel.StatusExpired {
			status = pb.RnuStatus_RNU_STATUS_EXPIRED
		}
		rnuEntries = append(rnuEntries, &pb.RnuEntry{
			SourceEntryId: entry.SourceEntryID,
			RnuId:         entry.RNUID, ReasonId: entry.ReasonID, SourceSystemId: entry.SourceSystemID,
			StartDate: protomapping.ToProtoTimestamp(entry.StartDate), EndDate: protomapping.ToProtoTimestamp(entry.EndDate),
			IndexDate: protomapping.ToProtoTimestamp(entry.IndexDate), Status: status,
		})
	}
	return &pb.GetCompanyIndicatorsSummaryResponse{
		Company:     &pb.CompanyInfo{Bin: result.Company.BIN, Name: result.Company.NameRu, FullName: result.Company.FullNameRu, NameKk: result.Company.NameKk, FullNameKk: result.Company.FullNameKk, Pid: result.Company.PID, RiskScore: result.Risk.RiskScore, RiskLevel: toProtoRiskLevel(result.Risk.RiskLevel), CountryCode: result.Company.CountryCode, RegistrationYear: int32(result.Company.Year), IsCustomer: result.Company.Customer != 0, IsSupplier: result.Company.Supplier != 0},
		Summary:     toProtoIndicatorSummary(result.Summary),
		LastUpdated: protomapping.ToProtoTimestamp(result.LastUpdated),
		Risk:        toProtoRiskSummary(result.Risk),
		RnuEntries:  rnuEntries,
	}
}

func toProtoIndicatorSummary(summary *companyindicatorsmodel.IndicatorSummary) *pb.IndicatorSummary {
	stats := make([]*pb.IndicatorSummaryStat, 0, len(summary.IndicatorStats))
	for _, stat := range summary.IndicatorStats {
		stats = append(stats, toProtoIndicatorSummaryStat(stat))
	}
	return &pb.IndicatorSummary{
		TotalCount: summary.TotalCount, SelectedYearCount: summary.SelectedYearCount,
		DumpingContractsCount: summary.DumpingContractsCount, MinimalDumpingContractsCount: summary.MinimalDumpingContractsCount,
		ContractDiffCount: summary.ContractDiffCount, ContractFragmentationCount: summary.ContractFragmentationCount,
		CustomerSupplierPairCount: summary.CustomerSupplierPairCount, ProblematicContractsCount: summary.ProblematicContractsCount,
		FrequentCobiddersCount: summary.FrequentCobiddersCount, AnomalousPricesCount: summary.AnomalousPricesCount,
		CustomerSupplierPairYearlyCount: summary.CustomerSupplierPairYearlyCount,
		FrequentCobiddersPairsCount:     summary.FrequentCobiddersPairsCount, FrequentCobiddersTriplesCount: summary.FrequentCobiddersTriplesCount,
		FrequentCobiddersPairsYearlyCount: summary.FrequentCobiddersPairsYearlyCount, FrequentCobiddersTriplesYearlyCount: summary.FrequentCobiddersTriplesYearlyCount,
		IndicatorStats: stats,
	}
}

func toProtoIndicatorSummaryStat(stat companyindicatorsmodel.IndicatorSummaryStat) *pb.IndicatorSummaryStat {
	breakdown := make([]*pb.IndicatorSummaryBreakdown, 0, len(stat.Breakdown))
	for _, item := range stat.Breakdown {
		breakdown = append(breakdown, &pb.IndicatorSummaryBreakdown{Key: item.Key, Label: item.Label, TotalCount: item.TotalCount, SelectedYearCount: item.SelectedYearCount, YearlyCounts: toProtoIndicatorYearCounts(item.YearlyCounts)})
	}
	return &pb.IndicatorSummaryStat{IndicatorType: toProtoIndicatorType(stat.IndicatorType), TotalCount: stat.TotalCount, SelectedYearCount: stat.SelectedYearCount, YearlyCounts: toProtoIndicatorYearCounts(stat.YearlyCounts), Breakdown: breakdown}
}

func toProtoIndicatorYearCounts(counts []companyindicatorsmodel.IndicatorYearCount) []*pb.IndicatorYearCount {
	result := make([]*pb.IndicatorYearCount, 0, len(counts))
	for _, count := range counts {
		result = append(result, &pb.IndicatorYearCount{Year: count.Year, Count: count.Count})
	}
	return result
}

func toProtoRiskSummary(summary *companyindicatorsmodel.RiskSummary) *pb.CompanyRiskSummary {
	trend := make([]*pb.CompanyRiskTrendPoint, 0, len(summary.Trend))
	for _, point := range summary.Trend {
		trend = append(trend, &pb.CompanyRiskTrendPoint{Period: point.Period, RiskScore: point.RiskScore, RiskLevel: toProtoRiskLevel(point.RiskLevel), ContractsCount: point.ContractsCount})
	}
	return &pb.CompanyRiskSummary{RiskScore: summary.RiskScore, RiskLevel: toProtoRiskLevel(summary.RiskLevel), SuspiciousContractsCount: summary.SuspiciousContracts, HighRiskContractsCount: summary.HighRiskContracts, MediumRiskContractsCount: summary.MediumRiskContracts, LowRiskContractsCount: summary.LowRiskContracts, Trend: trend}
}

func toProtoRiskLevel(level string) pb.RiskLevel {
	switch strings.ToLower(level) {
	case "low":
		return pb.RiskLevel_RISK_LEVEL_LOW
	case "medium":
		return pb.RiskLevel_RISK_LEVEL_MEDIUM
	case "high":
		return pb.RiskLevel_RISK_LEVEL_HIGH
	default:
		return pb.RiskLevel_RISK_LEVEL_UNSPECIFIED
	}
}
