import { describe, expect, it } from "vitest";
import { getIndicatorDimensionMode } from "./indicator-dimension-column";

describe("indicator dimension column", () => {
  it("matches the year and region filter matrix", () => {
    expect(getIndicatorDimensionMode()).toBe("year-region");
    expect(getIndicatorDimensionMode(2026)).toBe("region");
    expect(getIndicatorDimensionMode(undefined, 3)).toBe("year");
    expect(getIndicatorDimensionMode(2026, 3)).toBe("hidden");
  });
});
