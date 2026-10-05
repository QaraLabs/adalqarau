import { describe, expect, it } from "vitest";
import { FUNNEL_PARAMETERS, FUNNEL_UNITS } from "./funnel-fixture";
import {
  controlLimits,
  funnelStatus,
  limitCurve,
  pooledRate,
  rankUnits,
  shrunkRate,
  Z_95,
  Z_998,
} from "./funnel-math";

describe("funnel math on the paper fixture", () => {
  it("reproduces the pooled rate recorded with the fixture", () => {
    expect(pooledRate(FUNNEL_UNITS)).toBeCloseTo(
      FUNNEL_PARAMETERS.pooledMean,
      15,
    );
  });

  it.each(FUNNEL_UNITS)("reproduces raw and shrunk rates of $id", (unit) => {
    expect((1000 * unit.k) / unit.n).toBeCloseTo(unit.rate, 9);
    expect(
      1000 *
        shrunkRate(
          unit.k,
          unit.n,
          FUNNEL_PARAMETERS.alpha,
          FUNNEL_PARAMETERS.beta,
        ),
    ).toBeCloseTo(unit.eb, 9);
  });

  it("moves the small noisy unit from first by raw rate to lower by shrunk rate", () => {
    const ranked = rankUnits(FUNNEL_UNITS, FUNNEL_PARAMETERS);
    const small = ranked.find((unit) => unit.id === "U02");
    expect(small?.rankByRaw).toBe(1);
    expect(small?.rankByCount).toBe(20);
    expect(small?.rankByShrunk).toBeGreaterThan(1);
    // Every rank from 1 to 20 is used exactly once per metric.
    for (const key of ["rankByCount", "rankByRaw", "rankByShrunk"] as const) {
      expect(new Set(ranked.map((unit) => unit[key])).size).toBe(20);
    }
  });
});

describe("control limits", () => {
  it("is symmetric around p0 and narrows with n", () => {
    const p0 = 0.013;
    const small = controlLimits(p0, 1000, Z_95);
    const large = controlLimits(p0, 100000, Z_95);
    expect(small.upper - p0).toBeCloseTo(p0 - small.lower, 15);
    expect(large.upper - large.lower).toBeLessThan(small.upper - small.lower);
    expect(small.upper - p0).toBeCloseTo(
      Z_95 * Math.sqrt((p0 * (1 - p0)) / 1000),
      15,
    );
  });

  it("classifies units against the 95% and 99.8% limits", () => {
    const p0 = 0.01;
    const upper998 = controlLimits(p0, 10000, Z_998).upper;
    const upper95 = controlLimits(p0, 10000, Z_95).upper;
    const lower95 = controlLimits(p0, 10000, Z_95).lower;
    const at = (rate: number) => ({ id: "x", n: 10000, k: rate * 10000 });
    expect(funnelStatus(at(upper998 + 0.001), p0)).toBe("above998");
    expect(funnelStatus(at((upper95 + upper998) / 2), p0)).toBe("above95");
    expect(funnelStatus(at(p0), p0)).toBe("within");
    expect(funnelStatus(at(lower95 - 0.001), p0)).toBe("below95");
  });

  it("clamps curve points to the drawable range", () => {
    const curve = limitCurve(0.013, Z_998, "lower", 500, 600000, 30, 10);
    expect(curve).toHaveLength(11);
    expect(curve[0]?.[0]).toBeCloseTo(500, 6);
    expect(curve.at(-1)?.[0]).toBeCloseTo(600000, 3);
    expect(curve.every(([, rate]) => rate >= 0 && rate <= 30)).toBe(true);
  });
});
