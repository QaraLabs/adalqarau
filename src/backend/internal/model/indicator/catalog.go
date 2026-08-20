package indicator

import "github.com/QaraLabs/adalqarau/src/backend/internal/model/region"

const (
	ContractSumIncrease   = "CONTRACT_SUM_INCREASE"
	SuperDumping          = "SUPER_DUMPING"
	MinimalDumping        = "MINIMAL_DUMPING"
	AcceleratedPayments   = "ACCELERATED_PAYMENTS"
	AnomalousPrices       = "ANOMALOUS_PRICES"
	ContractFragmentation = "CONTRACT_FRAGMENTATION"
	PartnershipIntensity  = "PARTNERSHIP_INTENSITY"
	JointBidders          = "JOINT_BIDDERS"
	SeasonalYearEndSpike  = "SEASONAL_YEAR_END_SPIKE"
	DuplicatePlanCosts    = "DUPLICATE_PLAN_COSTS"
	UnitQuantityAnomalies = "UNIT_QUANTITY_ANOMALIES"
)

const (
	KeySeasonalYearEndSpike  = "seasonal_year_end_spike"
	KeyDuplicatePlanCosts    = "duplicate_plan_costs"
	KeyUnitQuantityAnomalies = "unit_quantity_anomalies"
)

const (
	LegacyEventContractSumIncrease   int32 = 1
	LegacyEventPartnershipIntensity  int32 = 2
	LegacyEventAcceleratedPayments   int32 = 3
	LegacyEventSuperDumping          int32 = 5
	LegacyEventMinimalDumping        int32 = 6
	LegacyEventJointBidders          int32 = 7
	LegacyEventAnomalousPrices       int32 = 8
	LegacyEventContractFragmentation int32 = 9
	LegacyEventSeasonalYearEndSpike  int32 = 11
	LegacyEventDuplicatePlanCosts    int32 = 12
	LegacyEventUnitQuantityAnomalies int32 = 13
)

type AccessPolicy uint8

const (
	AccessPublic AccessPolicy = iota + 1
	AccessAdminFeature
)

type Definition struct {
	Indicator   string
	Label       string
	Route       string
	JobName     string
	FeatureFlag string
	Access      AccessPolicy
	Dashboard   bool
	Task        bool
	LegacyEvent int32
}

func Catalog() []Definition {
	return []Definition{
		{
			Indicator: ContractSumIncrease, Label: "Рост суммы договора после заключения",
			Route: "/indicators/CONTRACT_SUM_INCREASE", JobName: "contract_sum_increase",
			Access: AccessPublic, Dashboard: true, Task: true, LegacyEvent: LegacyEventContractSumIncrease,
		},
		{
			Indicator: SuperDumping, Label: "Значительная скидка от плановой суммы",
			Route: "/indicators/SUPER_DUMPING", JobName: "super_dumping",
			Access: AccessPublic, Dashboard: true, Task: true, LegacyEvent: LegacyEventSuperDumping,
		},
		{
			Indicator: MinimalDumping, Label: "Цена почти без снижения",
			Route: "/indicators/MINIMAL_DUMPING", JobName: "minimal_dumping",
			Access: AccessPublic, Dashboard: true, Task: true, LegacyEvent: LegacyEventMinimalDumping,
		},
		{
			Indicator: AcceleratedPayments, Label: "Первый платёж вскоре после заключения",
			Route: "/indicators/ACCELERATED_PAYMENTS", JobName: "accelerated_payments",
			Access: AccessPublic, Dashboard: true, Task: true, LegacyEvent: LegacyEventAcceleratedPayments,
		},
		{
			Indicator: AnomalousPrices, Label: "Отклонение от медианной цены",
			Route: "/indicators/ANOMALOUS_PRICES", JobName: "anomalous_prices",
			Access: AccessPublic, Dashboard: true, Task: true, LegacyEvent: LegacyEventAnomalousPrices,
		},
		{
			Indicator: ContractFragmentation, Label: "Дробление договоров у одного поставщика",
			Route: "/indicators/CONTRACT_FRAGMENTATION", JobName: "contract_fragmentation",
			Access: AccessPublic, Dashboard: true, Task: true, LegacyEvent: LegacyEventContractFragmentation,
		},
		{
			Indicator: PartnershipIntensity, Label: "Концентрация договоров заказчик–поставщик",
			Access: AccessPublic, Task: true, LegacyEvent: LegacyEventPartnershipIntensity,
		},
		{
			Indicator: JointBidders, Label: "Повторное совместное участие поставщиков",
			Access: AccessPublic, Task: true, LegacyEvent: LegacyEventJointBidders,
		},
		{
			Indicator: SeasonalYearEndSpike, Label: "Концентрация платежей в конце года",
			Route: "/indicators/seasonal-year-end-spike", JobName: KeySeasonalYearEndSpike,
			FeatureFlag: KeySeasonalYearEndSpike, Access: AccessAdminFeature, Dashboard: true, Task: true,
			LegacyEvent: LegacyEventSeasonalYearEndSpike,
		},
		{
			Indicator: DuplicatePlanCosts, Label: "Дублирующиеся позиции плана",
			Route: "/indicators/duplicate-plan-costs", JobName: KeyDuplicatePlanCosts,
			FeatureFlag: KeyDuplicatePlanCosts, Access: AccessAdminFeature, Dashboard: true, Task: true,
			LegacyEvent: LegacyEventDuplicatePlanCosts,
		},
		{
			Indicator: UnitQuantityAnomalies, Label: "Статистический выброс цены за единицу ТРУ",
			Route: "/indicators/unit-quantity-anomalies", JobName: KeyUnitQuantityAnomalies,
			FeatureFlag: KeyUnitQuantityAnomalies, Access: AccessAdminFeature, Dashboard: true, Task: true,
			LegacyEvent: LegacyEventUnitQuantityAnomalies,
		},
		{
			Indicator: DirectAwardConcentration, Label: "Концентрация прямых закупок у поставщика",
			Route: "/indicators/roadmap-signals", JobName: KeyDirectAwardConcentration,
			FeatureFlag: KeyDirectAwardConcentration,
			Access:      AccessAdminFeature, Dashboard: true,
		},
		{
			Indicator: RepeatedNeed, Label: "Точное повторение оплаченной потребности",
			Route: "/indicators/roadmap-signals", JobName: KeyRepeatedNeed,
			FeatureFlag: KeyRepeatedNeed,
			Access:      AccessAdminFeature, Dashboard: true,
		},
		{
			Indicator: MultiSupplierFragmentation, Label: "Краткосрочное дробление потребности",
			Route: "/indicators/roadmap-signals", JobName: KeyMultiSupplierFragmentation,
			FeatureFlag: KeyMultiSupplierFragmentation,
			Access:      AccessAdminFeature, Dashboard: true,
		},
		{
			Indicator: PaymentWithoutAct, Label: "Оплата при отсутствии акта в данных",
			Route: "/indicators/roadmap-signals", JobName: KeyPaymentWithoutAct,
			FeatureFlag: KeyPaymentWithoutAct,
			Access:      AccessAdminFeature, Dashboard: true,
		},
		{
			Indicator: SharedSupplierContacts, Label: "Совпадающие контакты поставщиков",
			Route: "/indicators/roadmap-signals", JobName: KeySharedSupplierContacts,
			FeatureFlag: KeySharedSupplierContacts,
			Access:      AccessAdminFeature, Dashboard: true,
		},
		{
			Indicator: AnomalousPrepayment, Label: "Выброс высокой предоплаты",
			Route: "/indicators/roadmap-signals", JobName: KeyAnomalousPrepayment,
			FeatureFlag: KeyAnomalousPrepayment,
			Access:      AccessAdminFeature, Dashboard: true,
		},
	}
}

func Lookup(id string) (Definition, bool) {
	for _, definition := range Catalog() {
		if definition.Indicator == id {
			return definition, true
		}
	}
	return Definition{}, false
}

func LookupLegacyEvent(id int32) (Definition, bool) {
	for _, definition := range Catalog() {
		if definition.LegacyEvent == id && id != 0 {
			return definition, true
		}
	}
	return Definition{}, false
}

func CatalogParams() ([]string, []string) {
	catalog := Catalog()
	ids := make([]string, 0, len(catalog))
	labels := make([]string, 0, len(catalog))
	for _, definition := range catalog {
		ids = append(ids, definition.Indicator)
		labels = append(labels, definition.Label)
	}
	return ids, labels
}

func DashboardCatalog() []Definition {
	catalog := Catalog()
	dashboard := make([]Definition, 0, len(catalog))
	for _, definition := range catalog {
		if definition.Dashboard {
			dashboard = append(dashboard, definition)
		}
	}
	return dashboard
}

func TaskCatalog() []Definition {
	catalog := Catalog()
	tasks := make([]Definition, 0, len(catalog))
	for _, definition := range catalog {
		if definition.Task {
			tasks = append(tasks, definition)
		}
	}
	return tasks
}

type ViewerAccess struct {
	IsAdmin            bool
	AccessibleFeatures map[string]bool
	Regions            region.Regions
	RegionsKnown       bool
}

func (access ViewerAccess) CanView(id string) bool {
	definition, ok := Lookup(id)
	if !ok {
		return false
	}
	if definition.Access == AccessPublic {
		return true
	}
	return definition.Access == AccessAdminFeature &&
		access.IsAdmin &&
		access.AccessibleFeatures[definition.FeatureFlag]
}

func (access ViewerAccess) CanViewNational(id string) bool {
	definition, ok := Lookup(id)
	if !ok {
		return false
	}
	if definition.Access == AccessPublic {
		return true
	}
	if !access.RegionsKnown || !access.CanView(id) {
		return false
	}
	_, hasAllRegionsAccess := access.Regions.AccessFilterInt64s()
	return hasAllRegionsAccess
}

func (access ViewerAccess) CanViewRegion(id string, regionID int32) bool {
	definition, ok := Lookup(id)
	if !ok {
		return false
	}
	if definition.Access == AccessPublic {
		return true
	}
	if !access.RegionsKnown || !access.CanView(id) {
		return false
	}
	allowedRegionIDs, hasAllRegionsAccess := access.Regions.AccessFilterInt64s()
	if hasAllRegionsAccess {
		return true
	}
	for _, allowedRegionID := range allowedRegionIDs {
		if int64(regionID) == allowedRegionID {
			return true
		}
	}
	return false
}

func (access ViewerAccess) CanViewAssignedScope(id string) bool {
	definition, ok := Lookup(id)
	if !ok {
		return false
	}
	if definition.Access == AccessPublic {
		return true
	}
	return access.RegionsKnown && access.CanView(id)
}

func (access ViewerAccess) LegacyEventIDs() []int32 {
	catalog := Catalog()
	ids := make([]int32, 0, len(catalog))
	for _, definition := range catalog {
		if definition.LegacyEvent != 0 && access.CanView(definition.Indicator) {
			ids = append(ids, definition.LegacyEvent)
		}
	}
	return ids
}

func (access ViewerAccess) TaskIndicatorIDs() []string {
	catalog := TaskCatalog()
	ids := make([]string, 0, len(catalog))
	for _, definition := range catalog {
		if access.CanViewAssignedScope(definition.Indicator) {
			ids = append(ids, definition.Indicator)
		}
	}
	return ids
}
