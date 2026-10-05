import { create } from "@bufbuild/protobuf";
import { IndicatorCountsSchema } from "@proto/company_indicators/v1/company_indicators_pb";
import { describe, expect, it } from "vitest";
import {
  defaultSummaryYear,
  groupIndicatorYearCounts,
  latestTimestamp,
  topCompanyIndicators,
} from "./overview";

describe("groupIndicatorYearCounts", () => {
  it("keeps catalog families and order", () => {
    const groups = groupIndicatorYearCounts([], []);
    expect(groups.map((group) => group.family)).toEqual([
      "costPrices",
      "planningFragmentation",
      "relationshipsConcentration",
      "paymentsExecution",
    ]);
    expect(groups.flatMap((group) => group.rows)).toHaveLength(17);
  });

  it("leaves indicators absent from the summary unknown, not zero", () => {
    const groups = groupIndicatorYearCounts(
      [
        { indicator: "SUPER_DUMPING", total: 12n },
        { indicator: "MINIMAL_DUMPING", total: 0n },
      ],
      [{ indicator: "SUPER_DUMPING", total: 30n }],
    );
    const rows = new Map(
      groups
        .flatMap((group) => group.rows)
        .map((row) => [row.indicator.analyticsKey, row]),
    );
    expect(rows.get("SUPER_DUMPING")).toMatchObject({
      count: 12,
      previous: 30,
    });
    expect(rows.get("MINIMAL_DUMPING")).toMatchObject({
      count: 0,
      previous: undefined,
    });
    expect(rows.get("JOINT_BIDDERS")?.count).toBeUndefined();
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
    expect(defaultSummaryYear(new Date(2026, 2, 31))).toBe(2025);
    expect(defaultSummaryYear(new Date(2026, 3, 1))).toBe(2026);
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
