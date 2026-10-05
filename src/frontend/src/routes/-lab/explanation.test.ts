import { describe, expect, it } from "vitest";
import type { LabExplainedContract } from "./explanation";
import {
  checkExplanation,
  EXPLANATION_SCENARIOS,
  EXPLANATION_TOLERANCE,
  factorState,
  waterfallSteps,
} from "./explanation";

describe("checkExplanation", () => {
  it("accepts the full and restricted fixtures", () => {
    for (const scenario of [
      EXPLANATION_SCENARIOS.full,
      EXPLANATION_SCENARIOS.restricted,
    ]) {
      const check = checkExplanation(scenario);
      expect(check.violations).toEqual([]);
      expect(check.total).toBeCloseTo(72.2, 9);
      expect(Math.abs(check.difference)).toBeLessThanOrEqual(
        EXPLANATION_TOLERANCE,
      );
    }
  });

  it("reports the audited defect of hidden factors without a restricted total", () => {
    const check = checkExplanation(EXPLANATION_SCENARIOS.inconsistent);
    expect(check.visibleSum).toBeCloseTo(57.2, 9);
    expect(check.violations).toEqual(["sumMismatch", "zeroContributionReason"]);
  });

  it("uses an inclusive rounding tolerance", () => {
    const contract = (sum: number): LabExplainedContract => ({
      ...EXPLANATION_SCENARIOS.full,
      score: 10,
      reasons: [],
      restrictedContribution: 0,
      factorBreakdowns: [
        {
          factor: "x",
          weight: 1,
          value: sum * 10,
          contribution: sum,
          available: true,
        },
      ],
    });
    expect(checkExplanation(contract(10.5)).violations).toEqual([]);
    expect(checkExplanation(contract(9.5)).violations).toEqual([]);
    expect(checkExplanation(contract(10.51)).violations).toEqual([
      "sumMismatch",
    ]);
  });

  it("flags unavailable factors that contribute", () => {
    const broken: LabExplainedContract = {
      ...EXPLANATION_SCENARIOS.full,
      score: 77,
      factorBreakdowns: EXPLANATION_SCENARIOS.full.factorBreakdowns.map(
        (factor) =>
          factor.factor === "payment_without_act"
            ? { ...factor, contribution: 5 }
            : factor,
      ),
    };
    expect(checkExplanation(broken).violations).toEqual([
      "unavailableContributes",
    ]);
  });
});

describe("factor states and waterfall", () => {
  it("separates zero signal from unavailable data", () => {
    const states = EXPLANATION_SCENARIOS.full.factorBreakdowns.map((factor) => [
      factor.factor,
      factorState(factor),
    ]);
    expect(states).toContainEqual(["fragmentation_risk", "zeroSignal"]);
    expect(states).toContainEqual(["payment_without_act", "unavailable"]);
    expect(states).toContainEqual(["low_competition", "contributing"]);
  });

  it("builds contiguous steps that end at the visible sum", () => {
    const steps = waterfallSteps(EXPLANATION_SCENARIOS.full.factorBreakdowns);
    expect(steps[0]).toMatchObject({ factor: "low_competition", start: 0 });
    for (let index = 1; index < steps.length; index += 1) {
      expect(steps[index]?.start).toBe(steps[index - 1]?.end);
    }
    expect(steps.at(-1)?.end).toBeCloseTo(72.2, 9);
  });
});
