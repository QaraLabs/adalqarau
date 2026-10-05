/**
 * Funnel plot for comparing flag rates of units (regions) of different size.
 *
 * Each unit has k findings out of n base records. Control limits around the
 * pooled rate p0 narrow as n grows, so a small unit is not singled out for a
 * rate that chance alone explains. Real units usually vary more than the
 * binomial model allows (over-dispersion), which would put most of them
 * outside the limits. Following Spiegelhalter (2005), the spread is measured
 * with winsorized z-scores; when it exceeds chance, an additive between-unit
 * variance tau² widens every limit.
 */

/** z for the two-sided 95% limit. */
export const Z_95 = 1.96;
/** z for the two-sided 99.8% limit. */
export const Z_998 = 3.09;

/** Share of z-scores pulled in at each end before estimating the spread. */
const WINSORIZE_SHARE = 0.1;

export type RateUnit = { id: string; n: number; k: number };

export type FunnelStatus = "above998" | "above95" | "within" | "below95";

/** Pooled proportion: all findings divided by all base records. */
export function pooledRate(units: readonly RateUnit[]): number {
  const totalN = units.reduce((sum, unit) => sum + unit.n, 0);
  if (totalN === 0) return 0;
  return units.reduce((sum, unit) => sum + unit.k, 0) / totalN;
}

/** Binomial variance of a proportion around p0 for a unit of size n. */
function samplingVariance(p0: number, n: number) {
  return (p0 * (1 - p0)) / n;
}

/**
 * p0 ± z·sqrt(p0(1−p0)/n + tau²). With tau² = 0 this is the normal
 * approximation to the binomial. The lower limit is not clamped; callers
 * clamp when drawing.
 */
export function controlLimits(p0: number, n: number, z: number, tau2 = 0) {
  const half = z * Math.sqrt(samplingVariance(p0, n) + tau2);
  return { lower: p0 - half, upper: p0 + half };
}

export type Dispersion = {
  /** Mean squared winsorized z-score; about 1 when only chance varies. */
  phi: number;
  /** Additive between-unit variance; 0 when the spread fits chance. */
  tau2: number;
  /** The spread between units exceeds what chance explains. */
  overdispersed: boolean;
};

function winsorize(values: readonly number[], share: number) {
  if (values.length < 3) return [...values];
  const sorted = [...values].sort((a, b) => a - b);
  const cut = Math.floor(sorted.length * share);
  const low = sorted[cut];
  const high = sorted[sorted.length - 1 - cut];
  return values.map((value) => Math.min(Math.max(value, low), high));
}

/**
 * Over-dispersion of the units around p0 (Spiegelhalter 2005). The
 * additive estimate is tau² = (I·phi − (I−1)) / (Σw − Σw²/Σw) with
 * w = 1/(p0(1−p0)/n), floored at zero.
 */
export function estimateDispersion(
  units: readonly RateUnit[],
  p0: number,
): Dispersion {
  const count = units.length;
  if (count < 2 || p0 <= 0 || p0 >= 1) {
    return { phi: 0, tau2: 0, overdispersed: false };
  }
  const z = units.map(
    (unit) => (unit.k / unit.n - p0) / Math.sqrt(samplingVariance(p0, unit.n)),
  );
  const winsorized = winsorize(z, WINSORIZE_SHARE);
  const phi = winsorized.reduce((sum, value) => sum + value * value, 0) / count;
  const overdispersed = count * phi > count - 1;
  if (!overdispersed) return { phi, tau2: 0, overdispersed };
  const weights = units.map((unit) => 1 / samplingVariance(p0, unit.n));
  const sumW = weights.reduce((sum, w) => sum + w, 0);
  const sumW2 = weights.reduce((sum, w) => sum + w * w, 0);
  const tau2 = Math.max(0, (count * phi - (count - 1)) / (sumW - sumW2 / sumW));
  return { phi, tau2, overdispersed };
}

export function funnelStatus(
  unit: RateUnit,
  p0: number,
  tau2 = 0,
): FunnelStatus {
  const raw = unit.k / unit.n;
  if (raw > controlLimits(p0, unit.n, Z_998, tau2).upper) return "above998";
  if (raw > controlLimits(p0, unit.n, Z_95, tau2).upper) return "above95";
  if (raw < controlLimits(p0, unit.n, Z_95, tau2).lower) return "below95";
  return "within";
}

/**
 * Points of one control-limit curve on a log-spaced n grid, as [n, rate per
 * 1,000] pairs clamped to [0, maxPerThousand].
 */
export function limitCurve(
  p0: number,
  z: number,
  side: "upper" | "lower",
  nMin: number,
  nMax: number,
  maxPerThousand: number,
  steps = 120,
  tau2 = 0,
): Array<[number, number]> {
  const logMin = Math.log10(nMin);
  const logMax = Math.log10(nMax);
  return Array.from({ length: steps + 1 }, (_, step) => {
    const n = 10 ** (logMin + ((logMax - logMin) * step) / steps);
    const limit = controlLimits(p0, n, z, tau2)[side] * 1000;
    return [n, Math.min(Math.max(limit, 0), maxPerThousand)];
  });
}

export type FunnelUnit = RateUnit & { rate: number; status: FunnelStatus };

export type FunnelSummary = {
  p0: number;
  dispersion: Dispersion;
  units: FunnelUnit[];
};

/**
 * Pooled rate, dispersion and the status of every unit against the limits
 * widened by that dispersion. Units without records are left out, because a
 * rate over an empty base is undefined, not zero.
 */
export function summarizeFunnel(units: readonly RateUnit[]): FunnelSummary {
  const usable = units.filter((unit) => unit.n > 0);
  const p0 = pooledRate(usable);
  const dispersion = estimateDispersion(usable, p0);
  return {
    p0,
    dispersion,
    units: usable.map((unit) => ({
      ...unit,
      rate: unit.k / unit.n,
      status: funnelStatus(unit, p0, dispersion.tau2),
    })),
  };
}
