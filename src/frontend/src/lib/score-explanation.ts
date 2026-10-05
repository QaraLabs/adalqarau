/**
 * Builds a checkable explanation of a weighted risk score.
 *
 * The backend normalizes factor weights over the factors that had data for a
 * contract, multiplies each weight by the factor value (0-100), and rounds the
 * sum to an integer score. A factor without data is returned with
 * `available: false` and weight 0.
 * Contributions are rounded to two decimals, and factors the caller may not
 * see are removed from the response while their contribution stays in the
 * score. The explanation therefore lists every returned factor and reports
 * any gap between the listed contributions and the score as its own line, so
 * the parts always add up to the displayed total.
 */

export type ScoreFactor = {
  factor: string;
  weight: number;
  value: number;
  contribution: number;
  available?: boolean;
};

/**
 * - `contributing`: the factor had data and added to the score.
 * - `no_signal`: the factor had data and a weight, but did not fire.
 * - `not_counted`: the factor had data but weight 0, so it did not count
 *   toward the score.
 * - `unavailable`: the source data does not permit evaluating the factor, so
 *   it did not count toward the score.
 */
export type ScoreFactorStatus =
  | "contributing"
  | "no_signal"
  | "not_counted"
  | "unavailable";

export type ExplainedScoreFactor = ScoreFactor & { status: ScoreFactorStatus };

export type ScoreExplanation = {
  factors: ExplainedScoreFactor[];
  /** Sum of the listed contributions, rounded to one decimal. */
  listedTotal: number;
  /**
   * Score minus the listed total, rounded to one decimal. Non-zero when some
   * factors are not returned to the caller or because of rounding.
   */
  unlisted: number;
  score: number;
};

const STATUS_ORDER: Record<ScoreFactorStatus, number> = {
  contributing: 0,
  no_signal: 1,
  not_counted: 2,
  unavailable: 3,
};

function roundOne(value: number) {
  const rounded = Math.round(value * 10) / 10;
  return Object.is(rounded, -0) ? 0 : rounded;
}

export function factorStatus(factor: ScoreFactor): ScoreFactorStatus {
  if (factor.available === false) return "unavailable";
  if (factor.weight <= 0) return "not_counted";
  if (factor.contribution > 0) return "contributing";
  return "no_signal";
}

export function explainScore(
  factors: readonly ScoreFactor[],
  score: number,
): ScoreExplanation {
  const explained = factors
    .map((factor) => ({ ...factor, status: factorStatus(factor) }))
    .sort(
      (a, b) =>
        STATUS_ORDER[a.status] - STATUS_ORDER[b.status] ||
        b.contribution - a.contribution ||
        b.weight - a.weight,
    );
  const listedTotal = roundOne(
    explained.reduce(
      (sum, factor) =>
        factor.status === "contributing" ? sum + factor.contribution : sum,
      0,
    ),
  );
  return {
    factors: explained,
    listedTotal,
    unlisted: roundOne(score - listedTotal),
    score,
  };
}

/** Formats a contribution with an explicit sign and one decimal. */
export function formatSignedPoints(value: number) {
  const rounded = roundOne(value);
  return `${rounded > 0 ? "+" : rounded < 0 ? "−" : ""}${Math.abs(rounded).toFixed(1)}`;
}
