import { create } from "@bufbuild/protobuf";
import {
  IndicatorYearDataSchema,
  MarketYearStatsSchema,
  RegionIndicatorDataSchema,
  YearCountSchema,
} from "@proto/visualization/v1/visualization_pb";
import { describe, expect, it } from "vitest";
import {
  buildIndicatorYearChart,
  buildRegionalTrendsChart,
  buildRegionStackedChart,
  filterYearSeries,
  formatSignedPercent,
  getAllowedIndicators,
  getTopIndicatorYearStat,
  getTopRegion,
  getVisualizationCopy,
} from "./visualization-model";

describe("visualization selectors", () => {
  it("excludes only the current year when partial-year data is hidden", () => {
    const years = [{ year: 2024 }, { year: 2025 }, { year: 2026 }];

    expect(filterYearSeries(years, false, 2026)).toEqual([
      { year: 2024 },
      { year: 2025 },
    ]);
    expect(filterYearSeries(years, true, 2026)).toBe(years);
  });

  it("keeps main and partnership indicator groups distinct", () => {
    const main = getAllowedIndicators("main");
    const partnership = getAllowedIndicators("partnership");

    expect(main).toEqual([
      "CONTRACT_SUM_INCREASE",
      "CONTRACT_FRAGMENTATION",
      "SUPER_DUMPING",
      "MINIMAL_DUMPING",
      "ACCELERATED_PAYMENTS",
      "ANOMALOUS_PRICES",
      "SEASONAL_YEAR_END_SPIKE",
      "DUPLICATE_PLAN_COSTS",
      "UNIT_QUANTITY_ANOMALIES",
      "DIRECT_AWARD_CONCENTRATION",
      "REPEATED_NEED",
      "MULTI_SUPPLIER_FRAGMENTATION",
      "PAYMENT_WITHOUT_ACT",
      "SHARED_SUPPLIER_CONTACTS",
      "ANOMALOUS_PREPAYMENT",
    ]);
    expect(partnership).toEqual(["PARTNERSHIP_INTENSITY", "JOINT_BIDDERS"]);
    expect(getAllowedIndicators("all")).toEqual([...main, ...partnership]);
  });

  it("renders protected series consistently across every indicator dimension", () => {
    const copy = getVisualizationCopy();
    const indicators = [
      ["SEASONAL_YEAR_END_SPIKE", 1n],
      ["DUPLICATE_PLAN_COSTS", 2n],
      ["UNIT_QUANTITY_ANOMALIES", 3n],
      ["DIRECT_AWARD_CONCENTRATION", 4n],
      ["REPEATED_NEED", 5n],
      ["MULTI_SUPPLIER_FRAGMENTATION", 6n],
      ["PAYMENT_WITHOUT_ACT", 7n],
      ["SHARED_SUPPLIER_CONTACTS", 8n],
      ["ANOMALOUS_PREPAYMENT", 9n],
    ].map(([indicator, count]) =>
      create(IndicatorYearDataSchema, {
        indicator: String(indicator),
        label: String(indicator),
        years: [{ year: 2025, count: BigInt(count) }],
      }),
    );
    const regions = [
      create(RegionIndicatorDataSchema, {
        regionId: 1,
        regionName: "Astana",
        indicators: indicators.map((indicator) => ({
          indicator: indicator.indicator,
          label: indicator.label,
          count: indicator.years[0]?.count,
        })),
      }),
    ];

    const yearOption = buildIndicatorYearChart(
      indicators,
      [],
      "main",
      false,
      false,
      true,
      2026,
      copy,
    );
    const regionOption = buildRegionStackedChart(
      regions,
      "main",
      false,
      false,
      copy,
      { 1: "Astana" },
    );
    const trendOption = buildRegionalTrendsChart(
      indicators,
      [],
      [],
      [],
      [],
      "main",
      false,
      false,
      true,
      2026,
      copy,
    );
    const expectedLegend = [
      copy.indicators.SEASONAL_YEAR_END_SPIKE,
      copy.indicators.DUPLICATE_PLAN_COSTS,
      copy.indicators.UNIT_QUANTITY_ANOMALIES,
      copy.indicators.DIRECT_AWARD_CONCENTRATION,
      copy.indicators.REPEATED_NEED,
      copy.indicators.MULTI_SUPPLIER_FRAGMENTATION,
      copy.indicators.PAYMENT_WITHOUT_ACT,
      copy.indicators.SHARED_SUPPLIER_CONTACTS,
      copy.indicators.ANOMALOUS_PREPAYMENT,
    ];

    for (const option of [yearOption, regionOption, trendOption]) {
      expect((option.legend as { data: string[] }).data).toEqual(
        expectedLegend,
      );
    }

    const yearColors = (
      yearOption.series as Array<{ lineStyle: { color: string } }>
    ).map((series) => series.lineStyle.color);
    const regionColors = (
      regionOption.series as Array<{ itemStyle: { color: string } }>
    ).map((series) => series.itemStyle.color);
    const trendColors = (
      trendOption.series as Array<{ lineStyle: { color: string } }>
    ).map((series) => series.lineStyle.color);
    expect(new Set(yearColors).size).toBe(9);
    expect(regionColors).toEqual(yearColors);
    expect(trendColors).toEqual(yearColors);

    expect(
      getTopIndicatorYearStat(indicators, "main", true, 2026, copy)?.indicator,
    ).toBe("ANOMALOUS_PREPAYMENT");
    expect(getTopRegion(regions, "main", copy, { 1: "Astana" })).toMatchObject({
      regionId: 1,
      total: 45,
    });
  });

  it("does not apply unrelated normalization denominators to protected series", () => {
    const copy = getVisualizationCopy();
    const indicators = [
      "SEASONAL_YEAR_END_SPIKE",
      "DUPLICATE_PLAN_COSTS",
      "UNIT_QUANTITY_ANOMALIES",
    ].map((indicator, index) =>
      create(IndicatorYearDataSchema, {
        indicator,
        label: indicator,
        years: [{ year: 2025, count: BigInt(index + 1) }],
      }),
    );
    const marketYears = [
      create(MarketYearStatsSchema, {
        year: 2025,
        contracts10mCount: 1n,
        directContractsCount: 1n,
        items100kCount: 1n,
        uniquePairsCount: 1n,
      }),
    ];
    const regions = [
      create(RegionIndicatorDataSchema, {
        regionId: 1,
        regionName: "Astana",
        indicators: indicators.map((indicator) => ({
          indicator: indicator.indicator,
          label: indicator.label,
          count: indicator.years[0]?.count,
        })),
        contracts10mCount: 1n,
        directContractsCount: 1n,
        items100kCount: 1n,
        uniquePairsCount: 1n,
      }),
    ];
    const normalizationYears = [
      create(YearCountSchema, { year: 2025, count: 1n }),
    ];
    const options = [
      buildIndicatorYearChart(
        indicators,
        marketYears,
        "main",
        true,
        false,
        true,
        2026,
        copy,
      ),
      buildRegionStackedChart(regions, "main", true, false, copy, {
        1: "Astana",
      }),
      buildRegionalTrendsChart(
        indicators,
        normalizationYears,
        normalizationYears,
        normalizationYears,
        normalizationYears,
        "main",
        true,
        false,
        true,
        2026,
        copy,
      ),
    ];

    for (const option of options) {
      expect(
        (option.series as Array<{ data: unknown[] }>).map(
          (series) => series.data,
        ),
      ).toEqual([[null], [null], [null]]);
    }
  });

  it("formats positive, negative, and unchanged percentages", () => {
    expect(formatSignedPercent(12.34)).toBe("+12.3%");
    expect(formatSignedPercent(-4.56)).toBe("-4.6%");
    expect(formatSignedPercent(0)).toBe("0%");
  });
});
