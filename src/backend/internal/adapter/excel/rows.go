package excel

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/analysis"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/region"
	suspiciouscontracts "github.com/QaraLabs/adalqarau/src/backend/internal/model/suspicious_contracts"
)

func buildAnomalousPriceRow(price export.AnomalousPrice) []any {
	refEnstruName := ""
	if price.RefEnstruName != nil {
		refEnstruName = *price.RefEnstruName
	}

	return []any{
		price.ID,
		price.ContractID,
		"https://old.goszakup.gov.kz/ru/egzcontract/cpublic/show/" + strconv.FormatInt(price.ContractID, 10),
		price.RefEnstruCode,
		refEnstruName,
		price.RefUnitsCode,
		price.ActualPrice,
		floatValueOrDash(price.EnstruMedianPrice),
		floatValueOrDash(price.EnstruDeviationPct),
		floatValueOrDash(price.GoszakupMedianPrice),
		floatValueOrDash(price.GoszakupDeviationPct),
		floatValueOrDash(price.ComparedPrice),
		price.ComparedUnitCode,
		floatValueOrDash(price.GoszakupLowerQuartile),
		floatValueOrDash(price.GoszakupUpperQuartile),
		floatValueOrDash(price.GoszakupBoundaryPrice),
		anomalousPriceGroupSize(price),
		price.CustomerBin,
		price.SupplierBin,
		region.FromInt32(int32(price.RegionID)).String(),
		price.Year,
	}
}

func anomalousPriceGroupSize(price export.AnomalousPrice) any {
	if price.GoszakupGroupSize == nil {
		return "-"
	}
	return *price.GoszakupGroupSize
}

func buildContractDiffRow(diff analysis.ContractDiff) []any {
	return []any{
		diff.ID,
		diff.FirstID,
		fmt.Sprintf("https://old.goszakup.gov.kz/ru/egzcontract/cpublic/show/%d", diff.FirstID),
		diff.LastID,
		fmt.Sprintf("https://old.goszakup.gov.kz/ru/egzcontract/cpublic/show/%d", diff.LastID),
		floatValueOrDash(diff.FirstContractSum),
		floatValueOrDash(diff.LastContractSum),
		floatValueOrDash(diff.ContractSumDiffPercent),
		diff.CustomerBIN,
		diff.SupplierBIN,
		diff.ContractCount - 1,
		stringValueOrDash(diff.LastContractDate),
	}
}

func buildContractFragmentationRow(item analysis.ContractFragmentation) []any {
	monthNames := [...]string{
		"", "Январь", "Февраль", "Март", "Апрель", "Май", "Июнь",
		"Июль", "Август", "Сентябрь", "Октябрь", "Ноябрь", "Декабрь",
	}
	monthStart := strconv.Itoa(int(item.MonthStart))
	if item.MonthStart >= 1 && item.MonthStart <= 12 {
		monthStart = monthNames[item.MonthStart]
	}
	monthEnd := strconv.Itoa(int(item.MonthEnd))
	if item.MonthEnd >= 1 && item.MonthEnd <= 12 {
		monthEnd = monthNames[item.MonthEnd]
	}

	return []any{
		item.ID,
		item.CustomerBIN,
		stringValueOrDash(&item.Customer.NameRu),
		item.SupplierBIN,
		stringValueOrDash(&item.Supplier.NameRu),
		item.RefEnstruCode,
		item.FaktTradeName,
		region.FromInt32(item.RegionID).String(),
		item.Year,
		monthStart,
		monthEnd,
		item.MonthsCount,
		item.ContractCount,
		item.TotalSum,
		item.AvgMonthSum,
	}
}

func buildCustomerSupplierPairRow(pair analysis.CustomerSupplierPair) []any {
	return []any{
		pair.ID,
		pair.CustomerBIN,
		pair.SupplierBIN,
		pair.Count,
		fmt.Sprintf("%.2f", pair.CustomerPercentage),
		fmt.Sprintf("%.2f", pair.SupplierPercentage),
	}
}

func buildFrequentCobiddersHeaders(participantCount int32) []string {
	headers := []string{"ID", "БИН Участника 1", "БИН Участника 2"}
	if participantCount >= analysis.ParticipantCountTriples {
		headers = append(headers, "БИН Участника 3")
	}
	if participantCount >= analysis.ParticipantCountQuadruples {
		headers = append(headers, "БИН Участника 4")
	}
	headers = append(headers, "Количество совместных тендеров", "Всего тендеров участника 1", "Всего тендеров участника 2")
	if participantCount >= analysis.ParticipantCountTriples {
		headers = append(headers, "Всего тендеров участника 3")
	}
	if participantCount >= analysis.ParticipantCountQuadruples {
		headers = append(headers, "Всего тендеров участника 4")
	}
	headers = append(headers, "Процент участника 1 %", "Процент участника 2 %")
	if participantCount >= analysis.ParticipantCountTriples {
		headers = append(headers, "Процент участника 3 %")
	}
	if participantCount >= analysis.ParticipantCountQuadruples {
		headers = append(headers, "Процент участника 4 %")
	}
	return append(headers, "Макс. процент %", "Регион", "Год")
}

func buildFrequentCobidderRow(cobidder analysis.FrequentCobidder, participantCount int32) []any {
	row := []any{cobidder.ID, cobidder.ParticipantBIN1, cobidder.ParticipantBIN2}
	if participantCount >= analysis.ParticipantCountTriples {
		row = append(row, valueOr(cobidder.ParticipantBIN3, ""))
	}
	if participantCount >= analysis.ParticipantCountQuadruples {
		row = append(row, valueOr(cobidder.ParticipantBIN4, ""))
	}

	row = append(row, cobidder.JointTenderCount, cobidder.Participant1Total, cobidder.Participant2Total)
	if participantCount >= analysis.ParticipantCountTriples {
		row = append(row, valueOr(cobidder.Participant3Total, 0))
	}
	if participantCount >= analysis.ParticipantCountQuadruples {
		row = append(row, valueOr(cobidder.Participant4Total, 0))
	}

	row = append(row, fmt.Sprintf("%.2f", cobidder.Participant1Percentage), fmt.Sprintf("%.2f", cobidder.Participant2Percentage))
	if participantCount >= analysis.ParticipantCountTriples {
		row = append(row, fmt.Sprintf("%.2f", valueOr(cobidder.Participant3Percentage, 0)))
	}
	if participantCount >= analysis.ParticipantCountQuadruples {
		row = append(row, fmt.Sprintf("%.2f", valueOr(cobidder.Participant4Percentage, 0)))
	}
	return append(row, fmt.Sprintf("%.2f", cobidder.MaxPercentage), region.FromInt32(cobidder.RegionID).String(), cobidder.Year)
}

func valueOr[T any](value *T, fallback T) T {
	if value == nil {
		return fallback
	}
	return *value
}

func buildProblematicContractRow(contract analysis.ProblematicContract) []any {
	return []any{
		contract.ID,
		contract.ContractNumberSys,
		contract.CrDate,
		contract.PayDate,
		contract.PaySum,
		fmt.Sprintf("%v", contract.ActTypes),
		contract.FaktTradeName,
		contract.CustomerBIN,
		contract.SupplierBIN,
		stringValueOrDash(contract.LastContractDate),
	}
}

type dumpingContract interface {
	GetID() int64
	GetContractNumberSys() string
	GetDumpingPercentage() float64
	GetTotalPlannedSum() float64
	GetTotalContractSum() float64
	GetFaktTradeName() string
	GetCustomerBIN() string
	GetSupplierBIN() string
	GetRegionID() int
	GetYear() int
	GetCreatedAt() string
	GetLastContractDate() *string
}

func buildDumpingContractRowGeneric[T dumpingContract](contract T) []any {
	return []any{
		contract.GetID(),
		"https://old.goszakup.gov.kz/ru/egzcontract/cpublic/show/" + strconv.FormatInt(contract.GetID(), 10),
		contract.GetContractNumberSys(),
		fmt.Sprintf("%.2f", contract.GetDumpingPercentage()),
		contract.GetTotalPlannedSum(),
		contract.GetTotalContractSum(),
		contract.GetFaktTradeName(),
		contract.GetCustomerBIN(),
		contract.GetSupplierBIN(),
		region.FromInt32(int32(contract.GetRegionID())).String(),
		contract.GetYear(),
		contract.GetCreatedAt(),
		stringValueOrDash(contract.GetLastContractDate()),
	}
}

const maxTopReasons = 3

func buildSuspiciousContractRow(item suspiciouscontracts.Contract) []any {
	reasons := make([]string, maxTopReasons)
	copy(reasons, item.TopReasons)
	level, scored := riskLevelRu(item.RiskLevel)
	var score any = item.Score
	if !scored {
		score = "-"
	}
	return []any{
		item.ContractNumber,
		item.ContractID,
		item.CustomerBIN,
		item.SupplierBIN,
		item.ContractSum,
		item.StatusID,
		score,
		level,
		reasons[0],
		reasons[1],
		reasons[2],
		item.LastUpdateDate.Format("2006-01-02 15:04:05"),
	}
}

// riskLevelRu names a review level, or reports false for a contract that has
// none because no factor of its score has evidence. Its score is a placeholder.
func riskLevelRu(level string) (string, bool) {
	switch strings.ToLower(level) {
	case "high":
		return "Высокий", true
	case "medium":
		return "Средний", true
	case "low":
		return "Низкий", true
	default:
		return "Недостаточно данных", false
	}
}
