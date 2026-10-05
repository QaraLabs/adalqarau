import { describe, expect, it } from "vitest";
import { bandForHypotheticalScore, parseRiskBand } from "./risk-band";

describe("parseRiskBand", () => {
  it.each([
    ["high", "high"],
    ["MEDIUM", "medium"],
    [" low ", "low"],
    ["critical", undefined],
    ["", undefined],
    [undefined, undefined],
  ])("parses %j as %j", (input, expected) => {
    expect(parseRiskBand(input)).toBe(expected);
  });
});

describe("bandForHypotheticalScore", () => {
  it.each([
    [80, "high"],
    [79, "medium"],
    [60, "medium"],
    [59, "low"],
    [0, "low"],
  ] as const)("puts %i in %s", (score, band) => {
    expect(bandForHypotheticalScore(score)).toBe(band);
  });
});
