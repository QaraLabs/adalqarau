import { describe, expect, it } from "vitest";
import {
  buildRateRows,
  computeRate,
  getRateContract,
  INDICATOR_RATE_CONTRACTS,
  RATE_SCALE,
} from "./indicator-rates";
import { PRODUCT_INDICATORS } from "./product-catalog";

describe("indicator rate contract", () => {
  it("covers every catalog indicator exactly once", () => {
    expect(Object.keys(INDICATOR_RATE_CONTRACTS).sort()).toEqual(
      PRODUCT_INDICATORS.map((indicator) => indicator.analyticsKey).sort(),
    );
  });

  it("gives every unavailable rate at least one reason and no base", () => {
    for (const contract of Object.values(INDICATOR_RATE_CONTRACTS)) {
      if (contract.status === "unavailable") {
        expect(contract.base).toBeNull();
        expect(contract.reasons.length).toBeGreaterThan(0);
      } else {
        expect(contract.base).not.toBeNull();
      }
    }
  });

  it.each([
    ["CONTRACT_FRAGMENTATION", ["unitMismatch", "yearMismatch"]],
    ["JOINT_BIDDERS", ["unitMismatch"]],
  ] as const)(
    "keeps %s counts-only because its base describes other records",
    (indicator, reasons) => {
      const contract = getRateContract(indicator);
      expect(contract.status).toBe("unavailable");
      expect(contract.status === "unavailable" && contract.reasons).toEqual(
        reasons,
      );
    },
  );

  it.each([
    ["CONTRACT_SUM_INCREASE", "contract", "contracts10m"],
    ["ANOMALOUS_PRICES", "planLine", "items100k"],
    ["PARTNERSHIP_INTENSITY", "customerSupplierPair", "uniquePairs"],
  ] as const)(
    "pairs %s findings with a base of the same unit",
    (indicator, unit, base) => {
      const contract = getRateContract(indicator);
      expect(contract).toMatchObject({
        status: "available",
        findingUnit: unit,
        base,
      });
    },
  );
});

describe("computeRate", () => {
  it.each([
    ["a missing count", null, 100, null],
    ["a missing base", 5, null, null],
    ["a zero base", 0, 0, null],
    ["a negative base", 1, -10, null],
    ["a count above its base", 11, 10, null],
    ["a non-finite base", 1, Number.POSITIVE_INFINITY, null],
    ["zero findings on a valid base", 0, 500, 0],
    ["findings on a valid base", 5, 2000, 2.5],
  ])("returns the expected value for %s", (_, count, base, expected) => {
    expect(computeRate(count, base)).toBe(expected);
  });

  it("scales per RATE_SCALE base units", () => {
    expect(computeRate(1, RATE_SCALE)).toBe(1);
  });
});

describe("buildRateRows", () => {
  const counts = new Map([
    [2023, 4],
    [2024, 6],
  ]);
  const bases = new Map([
    [2023, { contracts10m: 2000 }],
    [2025, { contracts10m: 1000 }],
  ]);

  it("keeps missing counts and bases as gaps, never zero", () => {
    const rows = buildRateRows(
      getRateContract("SUPER_DUMPING"),
      [2023, 2024, 2025],
      counts,
      bases,
    );
    expect(rows).toEqual([
      { key: 2023, count: 4, base: 2000, rate: 2 },
      { key: 2024, count: 6, base: null, rate: null },
      { key: 2025, count: null, base: 1000, rate: null },
    ]);
  });

  it("never reads a base for a counts-only indicator", () => {
    const rows = buildRateRows(
      getRateContract("JOINT_BIDDERS"),
      [2023],
      counts,
      new Map([[2023, { contracts10m: 2000, uniquePairs: 50 }]]),
    );
    expect(rows).toEqual([{ key: 2023, count: 4, base: null, rate: null }]);
  });
});
