import { describe, expect, it } from "vitest";
import { sparklineGeometry } from "./sparkline";

describe("sparklineGeometry", () => {
  it("scales from zero to the series maximum", () => {
    const { points } = sparklineGeometry([0, 5, 10], 100, 20, 2);
    expect(points).toEqual([
      { x: 2, y: 18 },
      { x: 50, y: 10 },
      { x: 98, y: 2 },
    ]);
  });

  it("keeps an all-zero series on the baseline", () => {
    const { points } = sparklineGeometry([0, 0], 100, 20, 2);
    expect(points.map((point) => point?.y)).toEqual([18, 18]);
  });

  it("splits the line at missing values", () => {
    const { points, segments } = sparklineGeometry(
      [1, undefined, 2, 2],
      100,
      20,
      2,
    );
    expect(points[1]).toBeUndefined();
    expect(segments.map((segment) => segment.length)).toEqual([1, 2]);
  });

  it("centres a single value", () => {
    const { points } = sparklineGeometry([3], 100, 20, 2);
    expect(points).toEqual([{ x: 50, y: 2 }]);
  });
});
