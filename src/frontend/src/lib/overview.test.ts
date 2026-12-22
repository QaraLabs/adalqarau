import { create } from "@bufbuild/protobuf";
import { IndicatorCountsSchema } from "@proto/company_indicators/v1/company_indicators_pb";
import { describe, expect, it } from "vitest";
import {
  defaultSummaryYear,
  groupIndicatorYearCounts,
  latestTimestamp,
  latestYearWithSignals,
  topCompanyIndicators,
  yearRange,
} from "./overview";

describe("groupIndicatorYearCounts", () => {
  it("keeps catalog families and order", () => {
    const groups = groupIndicatorYearCounts(new Map(), 2025);
    expect(groups.map((group) => group.family)).toEqual([
      "costPrices",
      "planningFragmentation",
      "relationshipsConcentration",
      "paymentsExecution",
    ]);
    expect(groups.flatMap((group) => group.rows)).toHaveLength(16);
  });

  it("leaves indicators absent from the summary unknown, not zero", () => {
    const groups = groupIndicatorYearCounts(
      new Map([
        [2024, [{ indicator: "SUPER_DUMPING", total: 30n }]],
        [
          2025,
          [
            { indicator: "SUPER_DUMPING", total: 12n },
            { indicator: "MINIMAL_DUMPING", total: 0n },
          ],
        ],
      ]),
      2025,
    );
    const rows = new Map(
      groups
        .flatMap((group) => group.rows)
        .map((row) => [row.indicator.analyticsKey, row]),
    );
    expect(rows.get("SUPER_DUMPING")).toMatchObject({
      count: 12,
      previous: 30,
      series: [
        { year: 2024, count: 30 },
        { year: 2025, count: 12 },
      ],
    });
    expect(rows.get("MINIMAL_DUMPING")).toMatchObject({
      count: 0,
      previous: undefined,
    });
    expect(rows.get("JOINT_BIDDERS")?.count).toBeUndefined();
  });
});

describe("latestYearWithSignals", () => {
  const summaries = new Map([
    [2023, [{ indicator: "SUPER_DUMPING", total: 4n }]],
    [2024, [{ indicator: "SUPER_DUMPING", total: 0n }]],
    [2025, undefined],
    [2026, [{ indicator: "SUPER_DUMPING", total: 9n }]],
  ]);

  it("skips years without findings and years after the limit", () => {
    expect(latestYearWithSignals(summaries, 2026)).toBe(2026);
    expect(latestYearWithSignals(summaries, 2025)).toBe(2023);
  });

  it("returns undefined when no year has findings", () => {
    expect(latestYearWithSignals(summaries, 2022)).toBeUndefined();
  });
});

describe("yearRange", () => {
  it("fills the gaps between the earliest and latest year", () => {
    expect(yearRange([2026, 2023])).toEqual([2023, 2024, 2025, 2026]);
    expect(yearRange([])).toEqual([]);
  });
});

describe("topCompanyIndicators", () => {
  it("returns non-zero indicators, largest first", () => {
    const counts = create(IndicatorCountsSchema, {
      superDumping: 2,
      jointBidders: 9,
      repeatedNeed: 5,
    });
    expect(
      topCompanyIndicators(counts, 2).map(({ key, count }) => [key, count]),
    ).toEqual([
      ["JOINT_BIDDERS", 9],
      ["REPEATED_NEED", 5],
    ]);
  });

  it("handles a missing counts message", () => {
    expect(topCompanyIndicators(undefined, 3)).toEqual([]);
  });
});

describe("defaultSummaryYear", () => {
  it("uses the previous year until April", () => {
    expect(defaultSummaryYear(new Date("2026-03-31T18:59:00Z"))).toBe(2025);
    expect(defaultSummaryYear(new Date("2026-03-31T19:00:00Z"))).toBe(2026);
  });
});

describe("latestTimestamp", () => {
  it("skips missing values and returns the latest", () => {
    expect(
      latestTimestamp([undefined, { seconds: 5n }, { seconds: 9n }, undefined]),
    ).toEqual({ seconds: 9n });
    expect(latestTimestamp(undefined)).toBeUndefined();
  });
});
