import { describe, expect, test } from "vitest";
import {
  buildMarketOption,
  buildRegionOption,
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
            { label: "Other", count: 9, indicator: "OTHER" },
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
});
