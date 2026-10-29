package companyindicators

// SignalCounts are a company's signal counts per indicator: over every
// year, or for Year. JointBidders counts pairs and triples together.
type SignalCounts struct {
	Year                       int32
	ContractSumIncrease        int32
	PartnershipIntensity       int32
	AcceleratedPayments        int32
	SuperDumping               int32
	MinimalDumping             int32
	JointBidders               int32
	JointBiddersPairs          int32
	JointBiddersTriples        int32
	AnomalousPrices            int32
	ContractFragmentation      int32
	SeasonalYearEndSpike       int32
	DuplicatePlanCosts         int32
	UnitQuantityAnomalies      int32
	DirectAwardConcentration   int32
	RepeatedNeed               int32
	MultiSupplierFragmentation int32
	PaymentWithoutAct          int32
	SharedSupplierContacts     int32
	AnomalousPrepayment        int32
	TotalCount                 int32
}

// AddSignals adds count signals of the indicator with the given key, such as
// super_dumping; joint_bidders_pairs and joint_bidders_triples also count as
// joint bidders. It reports false for a key that is not counted.
func (c *SignalCounts) AddSignals(indicator string, count int32) bool {
	switch indicator {
	case "contract_sum_increase":
		c.ContractSumIncrease += count
	case "partnership_intensity":
		c.PartnershipIntensity += count
	case "accelerated_payments":
		c.AcceleratedPayments += count
	case "super_dumping":
		c.SuperDumping += count
	case "minimal_dumping":
		c.MinimalDumping += count
	case "joint_bidders_pairs":
		c.JointBiddersPairs += count
		c.JointBidders += count
	case "joint_bidders_triples":
		c.JointBiddersTriples += count
		c.JointBidders += count
	case "anomalous_prices":
		c.AnomalousPrices += count
	case "contract_fragmentation":
		c.ContractFragmentation += count
	case "seasonal_year_end_spike":
		c.SeasonalYearEndSpike += count
	case "duplicate_plan_costs":
		c.DuplicatePlanCosts += count
	case "unit_quantity_anomalies":
		c.UnitQuantityAnomalies += count
	case "direct_award_concentration":
		c.DirectAwardConcentration += count
	case "repeated_need":
		c.RepeatedNeed += count
	case "multi_supplier_fragmentation":
		c.MultiSupplierFragmentation += count
	case "payment_without_act":
		c.PaymentWithoutAct += count
	case "shared_supplier_contacts":
		c.SharedSupplierContacts += count
	case "anomalous_prepayment":
		c.AnomalousPrepayment += count
	default:
		return false
	}
	c.TotalCount += count
	return true
}

// NewIndicatorSummary summarises a company's counts over every year
// (aggregate) and per year (yearly, newest first) for the company page. A
// year other than 0 selects the counts of that year.
func NewIndicatorSummary(aggregate SignalCounts, yearly []SignalCounts, year int32) *IndicatorSummary {
	selected := aggregate
	if year != 0 {
		selected = SignalCounts{}
		for _, row := range yearly {
			if row.Year == year {
				selected = row
				break
			}
		}
	}

	counts := aggregate
	if year != 0 {
		counts = selected
	}

	legacyYearly := selected
	if year == 0 {
		legacyYearly = sumCompanyIndicatorRows(yearly)
	}

	return &IndicatorSummary{
		TotalCount:                          counts.TotalCount,
		SelectedYearCount:                   selected.TotalCount,
		DumpingContractsCount:               counts.SuperDumping,
		MinimalDumpingContractsCount:        counts.MinimalDumping,
		ContractDiffCount:                   counts.ContractSumIncrease,
		ContractFragmentationCount:          counts.ContractFragmentation,
		CustomerSupplierPairCount:           counts.PartnershipIntensity,
		ProblematicContractsCount:           counts.AcceleratedPayments,
		FrequentCobiddersCount:              counts.JointBidders,
		AnomalousPricesCount:                counts.AnomalousPrices,
		SeasonalYearEndSpikeCount:           counts.SeasonalYearEndSpike,
		DuplicatePlanCostsCount:             counts.DuplicatePlanCosts,
		UnitQuantityAnomaliesCount:          counts.UnitQuantityAnomalies,
		CustomerSupplierPairYearlyCount:     legacyYearly.PartnershipIntensity,
		FrequentCobiddersPairsCount:         counts.JointBiddersPairs,
		FrequentCobiddersTriplesCount:       counts.JointBiddersTriples,
		FrequentCobiddersPairsYearlyCount:   legacyYearly.JointBiddersPairs,
		FrequentCobiddersTriplesYearlyCount: legacyYearly.JointBiddersTriples,
		IndicatorStats:                      buildIndicatorSummaryStats(aggregate, selected, yearly),
	}
}

func sumCompanyIndicatorRows(rows []SignalCounts) SignalCounts {
	total := SignalCounts{}
	for _, row := range rows {
		total.ContractSumIncrease += row.ContractSumIncrease
		total.PartnershipIntensity += row.PartnershipIntensity
		total.AcceleratedPayments += row.AcceleratedPayments
		total.SuperDumping += row.SuperDumping
		total.MinimalDumping += row.MinimalDumping
		total.JointBidders += row.JointBidders
		total.JointBiddersPairs += row.JointBiddersPairs
		total.JointBiddersTriples += row.JointBiddersTriples
		total.AnomalousPrices += row.AnomalousPrices
		total.ContractFragmentation += row.ContractFragmentation
		total.SeasonalYearEndSpike += row.SeasonalYearEndSpike
		total.DuplicatePlanCosts += row.DuplicatePlanCosts
		total.UnitQuantityAnomalies += row.UnitQuantityAnomalies
		total.TotalCount += row.TotalCount
	}
	return total
}

func buildIndicatorSummaryStats(
	aggregate SignalCounts,
	selected SignalCounts,
	yearly []SignalCounts,
) []IndicatorSummaryStat {
	return []IndicatorSummaryStat{
		buildIndicatorSummaryStat(
			IndicatorContractSumIncrease,
			aggregate.ContractSumIncrease,
			selected.ContractSumIncrease,
			yearly,
			func(row SignalCounts) int32 { return row.ContractSumIncrease },
			nil,
		),
		buildIndicatorSummaryStat(
			IndicatorPartnershipIntensity,
			aggregate.PartnershipIntensity,
			selected.PartnershipIntensity,
			yearly,
			func(row SignalCounts) int32 { return row.PartnershipIntensity },
			nil,
		),
		buildIndicatorSummaryStat(
			IndicatorAcceleratedPayments,
			aggregate.AcceleratedPayments,
			selected.AcceleratedPayments,
			yearly,
			func(row SignalCounts) int32 { return row.AcceleratedPayments },
			nil,
		),
		buildIndicatorSummaryStat(
			IndicatorSuperDumping,
			aggregate.SuperDumping,
			selected.SuperDumping,
			yearly,
			func(row SignalCounts) int32 { return row.SuperDumping },
			nil,
		),
		buildIndicatorSummaryStat(
			IndicatorMinimalDumping,
			aggregate.MinimalDumping,
			selected.MinimalDumping,
			yearly,
			func(row SignalCounts) int32 { return row.MinimalDumping },
			nil,
		),
		buildIndicatorSummaryStat(
			IndicatorJointBidders,
			aggregate.JointBidders,
			selected.JointBidders,
			yearly,
			func(row SignalCounts) int32 { return row.JointBidders },
			[]IndicatorSummaryBreakdown{
				buildIndicatorSummaryBreakdown(
					"pairs",
					"Пары",
					aggregate.JointBiddersPairs,
					selected.JointBiddersPairs,
					yearly,
					func(row SignalCounts) int32 { return row.JointBiddersPairs },
				),
				buildIndicatorSummaryBreakdown(
					"triples",
					"Тройки",
					aggregate.JointBiddersTriples,
					selected.JointBiddersTriples,
					yearly,
					func(row SignalCounts) int32 { return row.JointBiddersTriples },
				),
			},
		),
		buildIndicatorSummaryStat(
			IndicatorAnomalousPrices,
			aggregate.AnomalousPrices,
			selected.AnomalousPrices,
			yearly,
			func(row SignalCounts) int32 { return row.AnomalousPrices },
			nil,
		),
		buildIndicatorSummaryStat(
			IndicatorContractFragmentation,
			aggregate.ContractFragmentation,
			selected.ContractFragmentation,
			yearly,
			func(row SignalCounts) int32 { return row.ContractFragmentation },
			nil,
		),
		buildIndicatorSummaryStat(
			IndicatorSeasonalYearEndSpike,
			aggregate.SeasonalYearEndSpike,
			selected.SeasonalYearEndSpike,
			yearly,
			func(row SignalCounts) int32 { return row.SeasonalYearEndSpike },
			nil,
		),
		buildIndicatorSummaryStat(
			IndicatorDuplicatePlanCosts,
			aggregate.DuplicatePlanCosts,
			selected.DuplicatePlanCosts,
			yearly,
			func(row SignalCounts) int32 { return row.DuplicatePlanCosts },
			nil,
		),
		buildIndicatorSummaryStat(
			IndicatorUnitQuantityAnomalies,
			aggregate.UnitQuantityAnomalies,
			selected.UnitQuantityAnomalies,
			yearly,
			func(row SignalCounts) int32 { return row.UnitQuantityAnomalies },
			nil,
		),
		buildIndicatorSummaryStat(IndicatorDirectAwardConcentration,
			aggregate.DirectAwardConcentration, selected.DirectAwardConcentration, yearly,
			func(row SignalCounts) int32 { return row.DirectAwardConcentration }, nil),
		buildIndicatorSummaryStat(IndicatorRepeatedNeed,
			aggregate.RepeatedNeed, selected.RepeatedNeed, yearly,
			func(row SignalCounts) int32 { return row.RepeatedNeed }, nil),
		buildIndicatorSummaryStat(IndicatorMultiSupplierFragmentation,
			aggregate.MultiSupplierFragmentation, selected.MultiSupplierFragmentation, yearly,
			func(row SignalCounts) int32 { return row.MultiSupplierFragmentation }, nil),
		buildIndicatorSummaryStat(IndicatorPaymentWithoutAct,
			aggregate.PaymentWithoutAct, selected.PaymentWithoutAct, yearly,
			func(row SignalCounts) int32 { return row.PaymentWithoutAct }, nil),
		buildIndicatorSummaryStat(IndicatorSharedSupplierContacts,
			aggregate.SharedSupplierContacts, selected.SharedSupplierContacts, yearly,
			func(row SignalCounts) int32 { return row.SharedSupplierContacts }, nil),
		buildIndicatorSummaryStat(IndicatorAnomalousPrepayment,
			aggregate.AnomalousPrepayment, selected.AnomalousPrepayment, yearly,
			func(row SignalCounts) int32 { return row.AnomalousPrepayment }, nil),
	}
}

func buildIndicatorSummaryStat(
	indicator IndicatorType,
	totalCount int32,
	selectedYearCount int32,
	yearly []SignalCounts,
	count func(SignalCounts) int32,
	breakdown []IndicatorSummaryBreakdown,
) IndicatorSummaryStat {
	return IndicatorSummaryStat{
		IndicatorType:     indicator,
		TotalCount:        totalCount,
		SelectedYearCount: selectedYearCount,
		YearlyCounts:      buildIndicatorYearCounts(yearly, count),
		Breakdown:         breakdown,
	}
}

func buildIndicatorSummaryBreakdown(
	key string,
	label string,
	totalCount int32,
	selectedYearCount int32,
	yearly []SignalCounts,
	count func(SignalCounts) int32,
) IndicatorSummaryBreakdown {
	return IndicatorSummaryBreakdown{
		Key:               key,
		Label:             label,
		TotalCount:        totalCount,
		SelectedYearCount: selectedYearCount,
		YearlyCounts:      buildIndicatorYearCounts(yearly, count),
	}
}

func buildIndicatorYearCounts(
	yearly []SignalCounts,
	count func(SignalCounts) int32,
) []IndicatorYearCount {
	counts := make([]IndicatorYearCount, 0, len(yearly))
	for _, row := range yearly {
		value := count(row)
		if value == 0 {
			continue
		}
		counts = append(counts, IndicatorYearCount{
			Year:  row.Year,
			Count: value,
		})
	}
	return counts
}
