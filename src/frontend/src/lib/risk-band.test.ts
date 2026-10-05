import { describe, expect, it } from "vitest";
import { parseRiskBand } from "./risk-band";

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
