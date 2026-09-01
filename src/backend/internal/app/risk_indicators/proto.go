package riskindicators

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"

	indicatormodel "github.com/QaraLabs/adalqarau/src/backend/internal/model/indicator"
	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/indicators/v1"
	pbshared "github.com/QaraLabs/adalqarau/src/backend/internal/pb/shared/v1"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type seasonalPaymentEvidence struct {
	Sum  float64 `json:"sum"`
	Date string  `json:"date"`
}

type seasonalContractEvidence struct {
	ContractID        int64                     `json:"contract_id"`
	ContractNumberSys string                    `json:"contract_number_sys"`
	PaymentSum        float64                   `json:"payment_sum"`
	Payments          []seasonalPaymentEvidence `json:"payments"`
	PlanSum           float64                   `json:"plan_sum"`
	PlanCreatedAt     string                    `json:"plan_created_at"`
	Description       string                    `json:"normalized_description"`
}

type planEvidence struct {
	ContractID            int64    `json:"contract_id"`
	ContractPlanID        int64    `json:"contract_plan_id"`
	RefEnstruCode         string   `json:"ref_enstru_code"`
	RefEnstruName         *string  `json:"ref_enstru_name"`
	RefUnitsCode          string   `json:"ref_units_code"`
	PlanQuantity          float64  `json:"plan_quantity"`
	PlanPrice             float64  `json:"plan_price"`
	PlanSum               float64  `json:"plan_sum"`
	Prepayment            *float64 `json:"prepayment"`
	PlanCreatedAt         string   `json:"plan_created_at"`
	NormalizedDescription string   `json:"normalized_description"`
	NormalizedPrice       float64  `json:"normalized_price"`
	NormalizedQuantity    float64  `json:"normalized_quantity"`
	Price                 float64  `json:"price"`
	Count                 float64  `json:"count"`
}

func roadmapSignalsToProto(items []indicatormodel.RoadmapSignal) []*pbshared.RoadmapSignal {
	result := make([]*pbshared.RoadmapSignal, 0, len(items))
	for _, item := range items {
		result = append(result, roadmapSignalToProto(item))
	}
	return result
}

func roadmapSignalToProto(value indicatormodel.RoadmapSignal) *pbshared.RoadmapSignal {
	suppliers := make([]*pbshared.Supplier, 0, len(value.Suppliers))
	for _, item := range value.Suppliers {
		suppliers = append(suppliers, companyIdentityToSupplier(item))
	}
	result := &pbshared.RoadmapSignal{
		Indicator: value.Indicator, Id: value.ID, Suppliers: suppliers,
		Year: value.Year, RegionId: value.RegionID,
		ContractIds: value.ContractIDs, ContractPlanIds: value.ContractPlanIDs,
		RefEnstruCode: value.RefEnstruCode, RefEnstruName: value.RefEnstruName,
		RefUnitsCode: value.RefUnitsCode, AmountMetrics: value.AmountMetrics,
		ShareMetrics: value.ShareMetrics, CountMetrics: value.CountMetrics,
		Evidence: roadmapEvidence(value),
	}
	if value.Customer != nil {
		result.Customer = companyIdentityToCustomer(*value.Customer)
	}
	return result
}

func roadmapEvidence(value indicatormodel.RoadmapSignal) string {
	switch value.Indicator {
	case indicatormodel.KeyDirectAwardConcentration:
		return fmt.Sprintf("Доля поставщика %.1f%%; его договоров: %d; прямых договоров категории: %d", value.ShareMetrics["supplier_share"]*100, value.CountMetrics["supplier_contract_count"], value.CountMetrics["direct_contract_count"])
	case indicatormodel.KeyRepeatedNeed:
		return fmt.Sprintf("Точное повторение оплаченной потребности: %d договоров у %d поставщиков", value.CountMetrics["contract_count"], value.CountMetrics["supplier_count"])
	case indicatormodel.KeyMultiSupplierFragmentation:
		return fmt.Sprintf("Закупка раздроблена на %d договоров между %d поставщиками", value.CountMetrics["contract_count"], value.CountMetrics["supplier_count"])
	case indicatormodel.KeyPaymentWithoutAct:
		return fmt.Sprintf("Оплачено %.1f%% суммы договора при покрытии актами %.1f%%", value.ShareMetrics["paid_share"]*100, value.ShareMetrics["act_coverage"]*100)
	case indicatormodel.KeySharedSupplierContacts:
		return fmt.Sprintf("Общий контакт обнаружен у %d поставщиков", value.CountMetrics["supplier_count"])
	case indicatormodel.KeyAnomalousPrepayment:
		return fmt.Sprintf("Предоплата %.1f%% при медиане группы %.1f%%", value.ShareMetrics["prepayment_percentage"], value.ShareMetrics["group_median_prepayment"])
	default:
		return "Обнаружен риск-индикатор"
	}
}

func seasonalYearEndSpikesToProto(items []indicatormodel.SeasonalYearEndSpikeRecord) []*pb.SeasonalYearEndSpike {
	result := make([]*pb.SeasonalYearEndSpike, 0, len(items))
	for _, item := range items {
		result = append(result, seasonalYearEndSpikeToProto(item))
	}
	return result
}

func seasonalYearEndSpikeToProto(row indicatormodel.SeasonalYearEndSpikeRecord) *pb.SeasonalYearEndSpike {
	return &pb.SeasonalYearEndSpike{
		Id: row.ID, Customer: companyIdentityToCustomer(row.Customer), Supplier: companyIdentityToSupplier(row.Supplier),
		RegionId: row.RegionID, Year: row.Year, SpikeMonth: 12, SpikeMonthSum: row.DecemberSum,
		AverageMonthSum: averageNonSpikeMonth(row.TotalSum, row.DecemberSum), SpikeRatio: row.DecemberShare,
		YearTotalSum: row.TotalSum, ContractCount: row.ContractCount, Contracts: seasonalContracts(row.Evidence),
	}
}

func duplicatePlanCostsToProto(items []indicatormodel.DuplicatePlanCost) []*pb.DuplicatePlanCost {
	result := make([]*pb.DuplicatePlanCost, 0, len(items))
	for _, item := range items {
		result = append(result, duplicatePlanCostToProto(item))
	}
	return result
}

func duplicatePlanCostToProto(row indicatormodel.DuplicatePlanCost) *pb.DuplicatePlanCost {
	return &pb.DuplicatePlanCost{
		Id: row.ID, Customer: companyIdentityToCustomer(row.Customer), Supplier: companyIdentityToSupplier(row.Supplier),
		RegionId: row.RegionID, Year: row.Year, RefEnstruCode: row.RefEnstruCode,
		RefEnstruName: row.RefEnstruName, RefUnitsCode: row.RefUnitsCode,
		DuplicatePrice: duplicatePrice(row.DuplicateSum, row.DuplicateCount), DuplicateCount: row.DuplicateCount,
		DuplicateSum: row.DuplicateSum, PlanEvidence: evidenceList(row.Evidence),
	}
}

func unitQuantityAnomaliesToProto(items []indicatormodel.UnitQuantityAnomaly) []*pb.UnitQuantityAnomaly {
	result := make([]*pb.UnitQuantityAnomaly, 0, len(items))
	for _, item := range items {
		result = append(result, unitQuantityAnomalyToProto(item))
	}
	return result
}

func unitQuantityAnomalyToProto(row indicatormodel.UnitQuantityAnomaly) *pb.UnitQuantityAnomaly {
	return &pb.UnitQuantityAnomaly{
		Id: row.ID, Customer: companyIdentityToCustomer(row.Customer), Supplier: companyIdentityToSupplier(row.Supplier),
		RegionId: row.RegionID, Year: row.Year, RefEnstruCode: row.RefEnstruCode,
		RefEnstruName: row.RefEnstruName, RefUnitsCode: row.RefUnitsCode, PlanEvidence: firstEvidence(row.Evidence),
		Quantity: row.Quantity, Amount: row.Amount, UnitPrice: row.UnitPrice,
		GroupAvgUnitPrice: row.GroupAvgUnitPrice, GroupStddevUnitPrice: row.GroupStddevUnitPrice,
		Zscore: row.Zscore, GroupSize: row.GroupSize,
	}
}

func comparisonPositionsToProto(items []indicatormodel.UnitQuantityComparisonPosition) []*pb.UnitQuantityComparisonPosition {
	result := make([]*pb.UnitQuantityComparisonPosition, 0, len(items))
	for _, item := range items {
		name := item.RefEnstruName
		result = append(result, &pb.UnitQuantityComparisonPosition{
			ContractId: item.ContractID, ContractPlanId: item.ContractPlanID,
			Customer: companyIdentityToCustomer(item.Customer), Supplier: companyIdentityToSupplier(item.Supplier),
			RegionId: item.RegionID, Year: item.Year, RefEnstruCode: item.RefEnstruCode,
			RefEnstruName: &name, RefUnitsCode: item.RefUnitsCode, Quantity: item.Quantity,
			Amount: item.Amount, UnitPrice: item.UnitPrice, Suspicious: item.Suspicious,
		})
	}
	return result
}

func companyIdentityToCustomer(value indicatormodel.CompanyIdentity) *pbshared.Customer {
	return &pbshared.Customer{Bin: value.BIN, Name: value.Name, FullName: value.FullName, NameKk: value.NameKK, FullNameKk: value.FullNameKK}
}

func companyIdentityToSupplier(value indicatormodel.CompanyIdentity) *pbshared.Supplier {
	return &pbshared.Supplier{Bin: value.BIN, Name: value.Name, FullName: value.FullName, NameKk: value.NameKK, FullNameKk: value.FullNameKK}
}

func seasonalContracts(raw []byte) []*pb.SeasonalContractEvidence {
	if len(raw) == 0 {
		return nil
	}
	var items []seasonalContractEvidence
	if err := json.Unmarshal(raw, &items); err != nil {
		return nil
	}
	result := make([]*pb.SeasonalContractEvidence, 0, len(items))
	byID := make(map[int64]*pb.SeasonalContractEvidence, len(items))
	for _, item := range items {
		contract := byID[item.ContractID]
		if contract == nil {
			number := item.ContractNumberSys
			if number == "" {
				number = strings.TrimPrefix(item.Description, "Payment for contract ")
			}
			contract = &pb.SeasonalContractEvidence{ContractId: item.ContractID, ContractNumberSys: number}
			byID[item.ContractID] = contract
			result = append(result, contract)
		}
		payments := item.Payments
		if len(payments) == 0 && (item.PlanSum != 0 || item.PlanCreatedAt != "") {
			payments = []seasonalPaymentEvidence{{Sum: item.PlanSum, Date: item.PlanCreatedAt}}
		}
		for _, payment := range payments {
			contract.Payments = append(contract.Payments, &pb.SeasonalPayment{Sum: payment.Sum, Date: payment.Date})
			contract.PaymentSum += payment.Sum
		}
		if len(payments) == 0 {
			contract.PaymentSum += item.PaymentSum
		}
	}
	return result
}

func evidenceList(raw []byte) []*pbshared.RiskIndicatorPlanEvidence {
	if len(raw) == 0 {
		return nil
	}
	var list []planEvidence
	if err := json.Unmarshal(raw, &list); err != nil {
		var item planEvidence
		if itemErr := json.Unmarshal(raw, &item); itemErr != nil {
			return nil
		}
		list = []planEvidence{item}
	}
	result := make([]*pbshared.RiskIndicatorPlanEvidence, 0, len(list))
	for _, item := range list {
		result = append(result, evidenceToProto(item))
	}
	return result
}

func firstEvidence(raw []byte) *pbshared.RiskIndicatorPlanEvidence {
	list := evidenceList(raw)
	if len(list) == 0 {
		return nil
	}
	return list[0]
}

func evidenceToProto(item planEvidence) *pbshared.RiskIndicatorPlanEvidence {
	refEnstruName := item.RefEnstruName
	if refEnstruName == nil && item.NormalizedDescription != "" {
		refEnstruName = &item.NormalizedDescription
	}
	planPrice := item.PlanPrice
	if planPrice == 0 {
		planPrice = item.NormalizedPrice
	}
	if planPrice == 0 {
		planPrice = item.Price
	}
	planQuantity := item.PlanQuantity
	if planQuantity == 0 {
		planQuantity = item.NormalizedQuantity
	}
	if planQuantity == 0 {
		planQuantity = item.Count
	}
	return &pbshared.RiskIndicatorPlanEvidence{
		ContractId: item.ContractID, ContractPlanId: item.ContractPlanID, RefEnstruCode: item.RefEnstruCode,
		RefEnstruName: refEnstruName, RefUnitsCode: item.RefUnitsCode, PlanQuantity: planQuantity,
		PlanPrice: planPrice, PlanSum: item.PlanSum, Prepayment: item.Prepayment, PlanCreatedAt: item.PlanCreatedAt,
	}
}

func averageNonSpikeMonth(total, spike float64) float64 { return (total - spike) / 11 }

func duplicatePrice(sum float64, count int32) float64 {
	if count == 0 {
		return 0
	}
	return sum / float64(count)
}

func timeToProto(value *time.Time) *timestamppb.Timestamp {
	if value == nil || value.IsZero() {
		return nil
	}
	return timestamppb.New(*value)
}
