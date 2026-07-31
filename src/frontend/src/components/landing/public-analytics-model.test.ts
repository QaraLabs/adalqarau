import { describe, expect, test } from "vitest";
import { Region } from "@/lib/api/proto";
import { m } from "@/paraglide/messages.js";
import {
  buildIndicatorYearOption,
  buildMarketOption,
  buildRegionalTrendOption,
  buildRegionOption,
  localizeRegionName,
} from "./public-analytics-chart-options";
import {
  resolveAnalyticsRegion,
  resolveAnalyticsYear,
} from "./public-analytics-model";

const copy = {
  contracts: "Contracts",
  customers: "Customers",
  suppliers: "Suppliers",
  tooltipNormalized: "raw",
  regionIndicatorsTitle: "Indicators",
  regionFallback: (id: number) => `Region ${id}`,
};

describe("public analytics selection model", () => {
  test("falls back to latest available year and invalidates missing regions", () => {
    expect(resolveAnalyticsYear(2024, [2021, 2023, 2022])).toBe(2023);
    expect(resolveAnalyticsYear(2022, [2021, 2022])).toBe(2022);
    expect(resolveAnalyticsRegion("9", [1, 2])).toBe("1");
    expect(resolveAnalyticsRegion("2", [1, 2])).toBe("2");
    expect(resolveAnalyticsRegion("", [])).toBe("");
  });
});

describe("public analytics chart options", () => {
  test("localizes every generated region enum with authoritative labels", () => {
    const expected = [
      [Region.UNSPECIFIED, m.region_unspecified()],
      [Region.ASTANA, m.region_astana()],
      [Region.ALMATY, m.region_almaty()],
      [Region.SHYMKENT, m.region_shymkent()],
      [Region.ABAI, m.region_abai()],
      [Region.AKMOLA, m.region_akmola()],
      [Region.AKTOBE, m.region_aktobe()],
      [Region.ALMATY_REGION, m.region_almaty_region()],
      [Region.ATYRAU, m.region_atyrau()],
      [Region.EAST_KAZAKHSTAN, m.region_east_kazakhstan()],
      [Region.ZHAMBYL, m.region_zhambyl()],
      [Region.JETISU, m.region_jetisu()],
      [Region.WEST_KAZAKHSTAN, m.region_west_kazakhstan()],
      [Region.KARAGANDA, m.region_karaganda()],
      [Region.KOSTANAY, m.region_kostanay()],
      [Region.KYZYLORDA, m.region_kyzylorda()],
      [Region.MANGYSTAU, m.region_mangystau()],
      [Region.PAVLODAR, m.region_pavlodar()],
      [Region.NORTH_KAZAKHSTAN, m.region_north_kazakhstan()],
      [Region.TURKESTAN, m.region_turkestan()],
      [Region.ULYTAU, m.region_ulytau()],
    ] as const;

    for (const [region, label] of expected) {
      expect(localizeRegionName("server fallback", region)).toBe(label);
    }
    expect(localizeRegionName("Unknown", 999)).toBe("Unknown");
  });

  test("sorts market years and preserves normalized tooltip raw values", () => {
    const option = buildMarketOption(
      [
        {
          year: 2022,
          contractCount: 20,
          uniqueCustomers: 4,
          uniqueSuppliers: 2,
        },
        {
          year: 2021,
          contractCount: 10,
          uniqueCustomers: 2,
          uniqueSuppliers: 1,
        },
      ],
      "normalized",
      copy,
      "en",
    );
    expect((option.xAxis as { data: number[] }).data).toEqual([2021, 2022]);
    const series = option.series as Array<{ data: number[] }>;
    expect(series[0]?.data).toEqual([50, 100]);
    const tooltip = option.tooltip as {
      formatter: (params: unknown) => string;
    };
    expect(
      tooltip.formatter({
        axisValueLabel: "2021",
        seriesName: "Contracts",
        dataIndex: 0,
        value: 50,
        marker: "•",
      }),
    ).toContain("10");
  });

  test("builds heatmap data and excludes joint bidders", () => {
    const option = buildRegionOption(
      [
        {
          regionName: "One",
          regionId: 1,
          indicators: [
            { label: "Risk", count: 99, indicator: "JOINT_BIDDERS" },
            { label: "Other", count: 9, indicator: "SUPER_DUMPING" },
          ],
        },
      ],
      "en",
      copy,
    );
    const series = option.series as Array<{
      data: Array<{ raw: number; value: number[] }>;
    }>;
    expect(series[0]?.data).toHaveLength(1);
    expect(series[0]?.data[0]?.raw).toBe(9);
    expect(series[0]?.data[0]?.value[2]).toBeCloseTo(1);
  });

  test("keeps published indicators in public visualization slices", () => {
    const publishedIndicators = [
      "SEASONAL_YEAR_END_SPIKE",
      "DUPLICATE_PLAN_COSTS",
      "UNIT_QUANTITY_ANOMALIES",
    ].map((indicator) => ({
      indicator,
      label: indicator,
      years: [{ year: 2025, count: 99 }],
    }));
    const baseline = {
      indicator: "CONTRACT_SUM_INCREASE",
      label: "Baseline",
      years: [{ year: 2025, count: 1 }],
    };

    const yearOption = buildIndicatorYearOption(
      [baseline, ...publishedIndicators],
      "raw",
      "en",
      copy,
    );
    expect(
      (yearOption.series as Array<{ name: string }>).map(
        (series) => series.name,
      ),
    ).toEqual([
      "Baseline",
      "SEASONAL_YEAR_END_SPIKE",
      "DUPLICATE_PLAN_COSTS",
      "UNIT_QUANTITY_ANOMALIES",
    ]);

    const regionOption = buildRegionOption(
      [
        {
          regionName: "One",
          regionId: 1,
          indicators: [
            { indicator: baseline.indicator, label: baseline.label, count: 1 },
            ...publishedIndicators.map((indicator) => ({
              indicator: indicator.indicator,
              label: indicator.label,
              count: 99,
            })),
          ],
        },
      ],
      "en",
      copy,
    );
    const regionSeries = regionOption.series as Array<{
      data: Array<{ indicator: string }>;
    }>;
    expect(regionSeries[0]?.data.map((item) => item.indicator)).toEqual([
      "Baseline",
      "SEASONAL_YEAR_END_SPIKE",
      "DUPLICATE_PLAN_COSTS",
      "UNIT_QUANTITY_ANOMALIES",
    ]);

    const trendOption = buildRegionalTrendOption(
      {
        indicators: [baseline, ...publishedIndicators],
        contractsByYears: [{ year: 2025, count: 10 }],
      },
      "raw",
      "en",
      copy,
    );
    expect(
      (trendOption.series as Array<{ name: string }>).map(
        (series) => series.name,
      ),
    ).toEqual([
      "Contracts",
      "Baseline",
      "SEASONAL_YEAR_END_SPIKE",
      "DUPLICATE_PLAN_COSTS",
      "UNIT_QUANTITY_ANOMALIES",
    ]);
  });
});
