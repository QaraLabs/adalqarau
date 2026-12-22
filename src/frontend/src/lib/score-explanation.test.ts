import { describe, expect, it } from "vitest";
import {
  explainScore,
  factorCounterfactuals,
  factorStatus,
  formatSignedPoints,
  scoreSegments,
} from "./score-explanation";

const factor = (
  name: string,
  weight: number,
  value: number,
  contribution: number,
) => ({ factor: name, weight, value, contribution });

describe("factorStatus", () => {
  it.each([
    [factor("a", 0.25, 100, 25), "contributing"],
    [factor("b", 0.25, 0, 0), "no_signal"],
    [factor("c", 0, 0, 0), "not_counted"],
    [factor("d", 0, 100, 0), "not_counted"],
    [{ ...factor("e", 0, 0, 0), available: false }, "unavailable"],
  ])("classifies %j as %s", (input, expected) => {
    expect(factorStatus(input)).toBe(expected);
  });
});

describe("explainScore", () => {
  it("keeps every factor, including zero and unweighted ones", () => {
    const result = explainScore(
      [
        factor("not_counted", 0, 0, 0),
        factor("no_signal", 0.2, 0, 0),
        factor("small", 0.2, 40, 8),
        factor("large", 0.3, 100, 30),
      ],
      38,
    );

    expect(result.factors.map((item) => [item.factor, item.status])).toEqual([
      ["large", "contributing"],
      ["small", "contributing"],
      ["no_signal", "no_signal"],
      ["not_counted", "not_counted"],
    ]);
    expect(result.listedTotal).toBe(38);
    expect(result.unlisted).toBe(0);
  });

  it("reports the part of the score that the listed factors do not cover", () => {
    // A restricted factor contributed 15 points but was not returned.
    const result = explainScore(
      [factor("low_competition", 0.29, 100, 29.41), factor("x", 0.24, 0, 0)],
      44,
    );

    expect(result.listedTotal).toBe(29.4);
    expect(result.unlisted).toBe(14.6);
    expect(result.listedTotal + result.unlisted).toBe(result.score);
  });

  it("reports rounding in either direction", () => {
    expect(explainScore([factor("a", 1, 40, 40.4)], 40).unlisted).toBe(-0.4);
    expect(explainScore([factor("a", 1, 40, 40.5)], 41).unlisted).toBe(0.5);
  });

  it("explains a score with no returned factors", () => {
    const result = explainScore([], 12);
    expect(result.factors).toEqual([]);
    expect(result.listedTotal).toBe(0);
    expect(result.unlisted).toBe(12);
  });
});

describe("formatSignedPoints", () => {
  it.each([
    [12.345, "+12,3"],
    [0, "0,0"],
    [-0.04, "0,0"],
    [-0.4, "−0,4"],
  ])("formats %d as %s", (value, expected) => {
    expect(formatSignedPoints(value)).toBe(expected);
  });
});

describe("scoreSegments", () => {
  it("stacks contributing factors and ends the bar at the score", () => {
    const explanation = explainScore(
      [
        factor("large", 0.3, 100, 30),
        factor("small", 0.2, 40, 8),
        factor("quiet", 0.2, 0, 0),
      ],
      45,
    );
    expect(scoreSegments(explanation)).toEqual([
      { factor: "large", start: 0, end: 30 },
      { factor: "small", start: 30, end: 38 },
      { factor: null, start: 38, end: 45 },
    ]);
  });

  it("adds no not-itemized segment when the parts already add up", () => {
    const explanation = explainScore([factor("only", 0.5, 80, 40)], 40);
    expect(scoreSegments(explanation)).toEqual([
      { factor: "only", start: 0, end: 40 },
    ]);
  });
});

describe("factorCounterfactuals", () => {
  it("marks a factor decisive when removing it changes the band", () => {
    const explanation = explainScore(
      [factor("big", 0.3, 100, 30), factor("small", 0.2, 25, 5)],
      84,
    );
    expect(factorCounterfactuals(explanation)).toEqual([
      { factor: "big", scoreWithout: 54, bandWithout: "low", decisive: true },
      {
        factor: "small",
        scoreWithout: 79,
        bandWithout: "medium",
        decisive: true,
      },
    ]);
  });

  it("keeps the band when the rest of the score is enough", () => {
    const explanation = explainScore([factor("small", 0.1, 30, 3)], 92);
    expect(factorCounterfactuals(explanation)).toEqual([
      {
        factor: "small",
        scoreWithout: 89,
        bandWithout: "high",
        decisive: false,
      },
    ]);
  });

  it("ignores factors that did not fire or did not count", () => {
    const explanation = explainScore(
      [factor("quiet", 0.2, 0, 0), factor("absent", 0, 0, 0)],
      0,
    );
    expect(factorCounterfactuals(explanation)).toEqual([]);
  });
});
