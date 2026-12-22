import { formatDecimal } from "@/lib/formatters";
import type { RiskBand } from "@/lib/risk-band";
import { bandForHypotheticalScore } from "@/lib/risk-band";

/**
 * Builds a checkable explanation of a weighted risk score.
 *
 * The backend divides each configured weight by the sum of all of them,
 * multiplies it by the factor value (0-100), and rounds the sum to an integer
 * score. A factor without data is returned with `available: false` and adds
 * nothing; its weight is not passed to the others.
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

export type ScoreSegment = {
  /** Factor key, or `null` for the part of the score that is not itemized. */
  factor: string | null;
  start: number;
  end: number;
};

/**
 * The score as consecutive segments on a 0-100 scale, in the order of the
 * explanation list, followed by the not-itemized part when it is positive.
 * The last segment ends at the score, so the bar and the list agree.
 */
export function scoreSegments(explanation: ScoreExplanation): ScoreSegment[] {
  const segments: ScoreSegment[] = [];
  let cursor = 0;
  for (const factor of explanation.factors) {
    if (factor.status !== "contributing") continue;
    segments.push({
      factor: factor.factor,
      start: cursor,
      end: cursor + factor.contribution,
    });
    cursor += factor.contribution;
  }
  if (explanation.unlisted > 0) {
    segments.push({ factor: null, start: cursor, end: explanation.score });
  }
  return segments;
}

export type FactorCounterfactual = {
  factor: string;
  /** Score if this factor had not fired, rounded to an integer. */
  scoreWithout: number;
  bandWithout: RiskBand;
  /** The contract would fall into a different band without this factor. */
  decisive: boolean;
};

/**
 * What the score would be if one contributing factor had not fired. The
 * factor had data, so its weight stays in the normalization and the score
 * drops by exactly its contribution. The server rounds the score from an
 * unrounded sum, so a result can be off by up to half a point; a factor
 * whose removal lands within that margin of a threshold is still reported
 * by the rounded value.
 */
export function factorCounterfactuals(
  explanation: ScoreExplanation,
): FactorCounterfactual[] {
  const currentBand = bandForHypotheticalScore(explanation.score);
  return explanation.factors
    .filter((factor) => factor.status === "contributing")
    .map((factor) => {
      const scoreWithout = Math.max(
        0,
        Math.round(explanation.score - factor.contribution),
      );
      const bandWithout = bandForHypotheticalScore(scoreWithout);
      return {
        factor: factor.factor,
        scoreWithout,
        bandWithout,
        decisive: bandWithout !== currentBand,
      };
    });
}

/** Formats a contribution with an explicit sign and one decimal. */
export function formatSignedPoints(value: number) {
  const rounded = roundOne(value);
  return `${rounded > 0 ? "+" : rounded < 0 ? "−" : ""}${formatDecimal(Math.abs(rounded), 1)}`;
}
