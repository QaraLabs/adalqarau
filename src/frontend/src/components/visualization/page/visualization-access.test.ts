import { describe, expect, it } from "vitest";
import { Region, SortIndicator } from "@/lib/api/proto";
import { CONCRETE_REGIONS } from "@/lib/bindings";
import type { VisualizationAccess } from "./visualization-access";
import {
  getScopedVisualizationRegion,
  getVisualizationAvailabilityYears,
  sanitizeVisualizationIndicators,
} from "./visualization-access";

const indicators = [
  { indicator: "CONTRACT_SUM_INCREASE" },
  { indicator: "SEASONAL_YEAR_END_SPIKE" },
  { indicator: "DUPLICATE_PLAN_COSTS" },
  { indicator: "UNIT_QUANTITY_ANOMALIES" },
];
const allFlags = [
  {
    indicator: SortIndicator.SEASONAL_YEAR_END_SPIKE,
    accessible: true,
  },
  {
    indicator: SortIndicator.DUPLICATE_PLAN_COSTS,
    accessible: true,
  },
  {
    indicator: SortIndicator.UNIT_QUANTITY_ANOMALIES,
    accessible: true,
  },
];

describe("visualization access sanitizer", () => {
  it.each([
    {
      name: "unrestricted admin with flags sees national protected series",
      access: { isAdmin: true, flags: allFlags, regions: [] },
      scope: { type: "national" } as const,
      expected: indicators.map((item) => item.indicator),
    },
    {
      name: "an explicit complete region list grants national access",
      access: {
        isAdmin: true,
        flags: allFlags,
        regions: CONCRETE_REGIONS,
      },
      scope: { type: "national" } as const,
      expected: indicators.map((item) => item.indicator),
    },
    {
      name: "unspecified region grants national access",
      access: {
        isAdmin: true,
        flags: allFlags,
        regions: [Region.UNSPECIFIED],
      },
      scope: { type: "national" } as const,
      expected: indicators.map((item) => item.indicator),
    },
    {
      name: "admin without flags fails closed",
      access: { isAdmin: true, flags: undefined, regions: [] },
      scope: { type: "national" } as const,
      expected: ["CONTRACT_SUM_INCREASE"],
    },
    {
      name: "non-admin cannot use fixture flags",
      access: { isAdmin: false, flags: allFlags, regions: [] },
      scope: { type: "national" } as const,
      expected: ["CONTRACT_SUM_INCREASE"],
    },
    {
      name: "scoped admin cannot see national protected series",
      access: { isAdmin: true, flags: allFlags, regions: [Region.ASTANA] },
      scope: { type: "national" } as const,
      expected: ["CONTRACT_SUM_INCREASE"],
    },
    {
      name: "scoped admin sees protected series in an allowed region",
      access: { isAdmin: true, flags: allFlags, regions: [Region.ASTANA] },
      scope: { type: "region", regionId: Region.ASTANA } as const,
      expected: indicators.map((item) => item.indicator),
    },
    {
      name: "scoped admin cannot see protected series outside scope",
      access: { isAdmin: true, flags: allFlags, regions: [Region.ASTANA] },
      scope: { type: "region", regionId: Region.ALMATY } as const,
      expected: ["CONTRACT_SUM_INCREASE"],
    },
    {
      name: "missing region metadata fails closed for protected series",
      access: { isAdmin: true, flags: allFlags },
      scope: { type: "region", regionId: Region.ASTANA } as const,
      expected: ["CONTRACT_SUM_INCREASE"],
    },
  ])("$name", ({ access, scope, expected }) => {
    expect(
      sanitizeVisualizationIndicators(
        indicators,
        access as VisualizationAccess,
        scope,
      ).map((item) => item.indicator),
    ).toEqual(expected);
  });

  it.each([
    {
      indicator: "SEASONAL_YEAR_END_SPIKE",
      flag: "SORT_INDICATOR_SEASONAL_YEAR_END_SPIKE",
    },
    {
      indicator: "DUPLICATE_PLAN_COSTS",
      flag: SortIndicator.DUPLICATE_PLAN_COSTS,
    },
    {
      indicator: "UNIT_QUANTITY_ANOMALIES",
      flag: SortIndicator.UNIT_QUANTITY_ANOMALIES,
    },
  ])("isolates $indicator to its exact access flag", ({ indicator, flag }) => {
    const visible = sanitizeVisualizationIndicators(
      indicators,
      {
        isAdmin: true,
        flags: [{ indicator: flag, accessible: true }],
        regions: [],
      },
      { type: "national" },
    );

    expect(visible.map((item) => item.indicator)).toEqual([
      "CONTRACT_SUM_INCREASE",
      indicator,
    ]);
  });

  it("keeps a known public indicator and rejects unknown future IDs", () => {
    const visible = sanitizeVisualizationIndicators(
      [
        { indicator: "CONTRACT_SUM_INCREASE" },
        { indicator: "FUTURE_UNCLASSIFIED_INDICATOR" },
      ],
      { isAdmin: true, flags: allFlags, regions: [] },
      { type: "national" },
    );

    expect(visible.map((item) => item.indicator)).toEqual([
      "CONTRACT_SUM_INCREASE",
    ]);
  });

  it("discovers a protected-only year from an allowed regional trend", () => {
    const national = [{ years: [{ year: 2024, count: 2 }] }];
    const allowedRegional = [{ years: [{ year: 2025, count: 7 }] }];

    expect(getScopedVisualizationRegion([Region.ASTANA])).toBe(Region.ASTANA);
    expect(getScopedVisualizationRegion([])).toBeUndefined();
    expect(getScopedVisualizationRegion(CONCRETE_REGIONS)).toBeUndefined();
    expect(getScopedVisualizationRegion([Region.UNSPECIFIED])).toBeUndefined();
    expect(
      getVisualizationAvailabilityYears(national, allowedRegional, true),
    ).toEqual([2025, 2024]);
    expect(
      getVisualizationAvailabilityYears(national, allowedRegional, false),
    ).toEqual([2024]);
  });
});
