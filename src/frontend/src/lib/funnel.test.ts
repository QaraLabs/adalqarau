import { describe, expect, it } from "vitest";
import {
  controlLimits,
  estimateDispersion,
  funnelStatus,
  pooledRate,
  summarizeFunnel,
  Z_95,
} from "./funnel";

describe("controlLimits", () => {
  it("widens by the between-unit variance", () => {
    const narrow = controlLimits(0.02, 5000, Z_95);
    const wide = controlLimits(0.02, 5000, Z_95, 0.0001);
    expect(wide.upper - wide.lower).toBeGreaterThan(
      narrow.upper - narrow.lower,
    );
    expect(wide.upper - 0.02).toBeCloseTo(
      Z_95 * Math.sqrt((0.02 * 0.98) / 5000 + 0.0001),
      12,
    );
  });
});

describe("estimateDispersion", () => {
  it("finds no excess spread when every unit sits at the pooled rate", () => {
    const units = [
      { id: "a", n: 1000, k: 20 },
      { id: "b", n: 4000, k: 80 },
      { id: "c", n: 2500, k: 50 },
    ];
    expect(estimateDispersion(units, pooledRate(units))).toEqual({
      phi: 0,
      tau2: 0,
      overdispersed: false,
    });
  });

  it("estimates a positive tau² when units differ far beyond chance", () => {
    const units = [10, 20, 30, 40, 50, 60, 70, 80, 90, 100].map(
      (perThousand, index) => ({
        id: String(index),
        n: 10_000,
        k: perThousand * 10,
      }),
    );
    const p0 = pooledRate(units);
    const dispersion = estimateDispersion(units, p0);
    expect(dispersion.overdispersed).toBe(true);
    expect(dispersion.phi).toBeGreaterThan(1);
    expect(dispersion.tau2).toBeGreaterThan(0);
    // Without the adjustment almost every unit is flagged; with it, fewer.
    const flagged = (tau2: number) =>
      units.filter((unit) => funnelStatus(unit, p0, tau2) !== "within").length;
    expect(flagged(0)).toBeGreaterThan(flagged(dispersion.tau2));
  });

  it("handles too few units or a degenerate pooled rate", () => {
    expect(estimateDispersion([{ id: "a", n: 10, k: 1 }], 0.1)).toEqual({
      phi: 0,
      tau2: 0,
      overdispersed: false,
    });
    expect(
      estimateDispersion(
        [
          { id: "a", n: 10, k: 0 },
          { id: "b", n: 20, k: 0 },
        ],
        0,
      ).tau2,
    ).toBe(0);
  });
});

describe("summarizeFunnel", () => {
  it("drops units without a base and classifies the rest", () => {
    const summary = summarizeFunnel([
      { id: "empty", n: 0, k: 0 },
      { id: "a", n: 1000, k: 20 },
      { id: "b", n: 1000, k: 20 },
    ]);
    expect(summary.units.map((unit) => unit.id)).toEqual(["a", "b"]);
    expect(summary.p0).toBeCloseTo(0.02, 12);
    expect(summary.units.every((unit) => unit.status === "within")).toBe(true);
  });
});
