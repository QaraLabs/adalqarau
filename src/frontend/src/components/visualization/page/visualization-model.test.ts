import { describe, expect, it } from "vitest";
import {
  filterYearSeries,
  formatSignedPercent,
  getAllowedIndicators,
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

    expect(main).toContain("CONTRACT_SUM_INCREASE");
    expect(main).not.toContain("JOINT_BIDDERS");
    expect(partnership).toEqual(["PARTNERSHIP_INTENSITY", "JOINT_BIDDERS"]);
    expect(getAllowedIndicators("all")).toEqual([...main, ...partnership]);
  });

  it("formats positive, negative, and unchanged percentages", () => {
    expect(formatSignedPercent(12.34)).toBe("+12.3%");
    expect(formatSignedPercent(-4.56)).toBe("-4.6%");
    expect(formatSignedPercent(0)).toBe("0%");
  });
});
