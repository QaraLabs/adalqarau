import { describe, expect, it } from "vitest";
import { buildSuspiciousContractsDateStatusFilters } from "./-suspicious-contracts.model";

describe("suspicious-contract list filters", () => {
  it("maps selected dates and status groups to API request fields", () => {
    expect(
      buildSuspiciousContractsDateStatusFilters(
        "2026-09-01",
        "2026-09-29",
        "active",
      ),
    ).toEqual({
      updatedFrom: "2026-09-01",
      updatedThrough: "2026-09-29",
      contractStatusIds: [190n, 290n, 310n],
    });
  });

  it("omits empty dates and an unselected status", () => {
    expect(buildSuspiciousContractsDateStatusFilters("", "", "")).toEqual({
      updatedFrom: undefined,
      updatedThrough: undefined,
      contractStatusIds: undefined,
    });
  });
});
