import { describe, expect, it } from "vitest";
import {
  exactIntersections,
  generateMembership,
  inclusiveCount,
  LAB_INDICATORS,
  lift,
  pairs,
  SYNTHETIC_CONTRACT_COUNT,
} from "./cooccurrence";

const ORDER = ["A", "B", "C"] as const;
type Key = (typeof ORDER)[number];

const sample: { contractId: string; indicators: Key[] }[] = [
  { contractId: "1", indicators: ["A"] },
  { contractId: "2", indicators: ["B", "A"] },
  { contractId: "3", indicators: ["A", "B"] },
  { contractId: "4", indicators: ["A", "B", "C"] },
  { contractId: "5", indicators: ["C"] },
  { contractId: "6", indicators: [] },
];

describe("exactIntersections", () => {
  it("assigns every flagged contract to exactly one ordered combination", () => {
    const result = exactIntersections(sample, ORDER);
    expect(result.map((group) => group.indicators.join("+"))).toEqual([
      "A+B",
      "A",
      "C",
      "A+B+C",
    ]);
    expect(result[0]?.contractIds).toEqual(["2", "3"]);
    const flagged = sample.filter((item) => item.indicators.length > 0).length;
    expect(
      result.reduce((sum, group) => sum + group.contractIds.length, 0),
    ).toBe(flagged);
  });

  it("differs from the inclusive count, which also includes supersets", () => {
    expect(inclusiveCount(sample, ["A", "B"])).toBe(3);
    const exact = exactIntersections(sample, ORDER).find(
      (group) => group.indicators.join("+") === "A+B",
    );
    expect(exact?.contractIds).toHaveLength(2);
  });
});

describe("lift", () => {
  it("is one for independent indicators", () => {
    const independent = [
      { contractId: "1", indicators: ["A", "B"] as Key[] },
      { contractId: "2", indicators: ["A"] as Key[] },
      { contractId: "3", indicators: ["B"] as Key[] },
      { contractId: "4", indicators: [] as Key[] },
    ];
    expect(lift(independent, ["A", "B"])).toBeCloseTo(1, 12);
  });

  it("uses the whole population, including unflagged contracts", () => {
    // P(A∩B) = 3/6, P(A) = 4/6, P(B) = 3/6.
    expect(lift(sample, ["A", "B"])).toBeCloseTo(
      3 / 6 / ((4 / 6) * (3 / 6)),
      12,
    );
  });

  it("is undefined for single indicators and zero marginals", () => {
    expect(lift(sample, ["A"])).toBeNull();
    expect(
      lift([{ contractId: "1", indicators: ["A"] as Key[] }], ["A", "B"]),
    ).toBeNull();
  });
});

describe("generateMembership", () => {
  it("is deterministic for a seed", () => {
    const first = generateMembership();
    expect(first).toHaveLength(SYNTHETIC_CONTRACT_COUNT);
    expect(generateMembership()).toEqual(first);
    expect(generateMembership(SYNTHETIC_CONTRACT_COUNT, 1)).not.toEqual(first);
  });

  it("builds the deliberate dumping pattern above independence", () => {
    const memberships = generateMembership();
    expect(
      lift(memberships, ["SUPER_DUMPING", "CONTRACT_SUM_INCREASE"]),
    ).toBeGreaterThan(2);
  });

  it("lists every unordered indicator pair once", () => {
    expect(pairs(LAB_INDICATORS)).toHaveLength(15);
  });
});
