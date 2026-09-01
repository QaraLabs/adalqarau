import { describe, expect, it } from "vitest";
import {
  getLatestAvailableYear,
  getSortedYearsDesc,
} from "./indicator-filters";

describe("indicator filters", () => {
  it("selects the latest finite year from API values", () => {
    expect(getLatestAvailableYear(["2023", 2025, "2024"])).toBe(2025);
    expect(getLatestAvailableYear(["unknown", Number.POSITIVE_INFINITY])).toBe(
      undefined,
    );
    expect(getLatestAvailableYear(undefined)).toBeUndefined();
  });

  it("normalizes, deduplicates, and sorts years without mutating the input", () => {
    const years = ["2023", 2025, "2025", 2024] as const;

    expect(getSortedYearsDesc(years)).toEqual([2025, 2024, 2023]);
    expect(years).toEqual(["2023", 2025, "2025", 2024]);
  });
});
