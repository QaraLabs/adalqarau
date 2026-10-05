// Local mirror of the explanation fields declared in
// src/protobuf/api/suspicious_contracts/v1/suspicious_contracts.proto at commit
// 7755c195 (SuspiciousContract, FactorBreakdown, ScoreReason, FactorEvidence).
// The concept lab must not depend on generated code or on handlers that do not
// populate these fields yet, so the shapes are written by hand with the same
// field names that protobuf-es would generate. Keep them in step with the proto.

export type LabRiskLevel =
  | "RISK_LEVEL_UNSPECIFIED"
  | "RISK_LEVEL_LOW"
  | "RISK_LEVEL_MEDIUM"
  | "RISK_LEVEL_HIGH";

/** Subset of the FactorEvidence oneof used by the fixtures. */
export type LabFactorEvidence =
  | { case: "competition"; value: { participantCount: number } }
  | { case: "fragmentation"; value: { relatedContractCount: number } }
  | {
      case: "linkConcentration";
      value: { sharePercent: number; pairContractCount: number };
    }
  | {
      case: "dumpingEarlySumIncrease";
      value: {
        dumpingPercent: number;
        sumIncreasePercent: number;
        daysToFirstIncrease: number;
      };
    }
  | {
      case: "sharedSupplierContacts";
      value: { contactTypes: string[]; groupSize: number };
    }
  | {
      case: "collusiveCompetition";
      value: {
        jointTenderCount: number;
        distinctWinnerCount: number;
        winnerSwitchCount: number;
      };
    };

export type LabFactorBreakdown = {
  factor: string;
  /** Normalized weight among available factors; zero when unavailable. */
  weight: number;
  /** Factor value from 0 to 100. */
  value: number;
  /** weight * value. */
  contribution: number;
  /** Whether source data existed. Unavailable means "not evaluated". */
  available: boolean;
  evidence?: LabFactorEvidence;
};

export type LabScoreReason = {
  factor: string;
  contribution: number;
  evidence?: LabFactorEvidence;
};

export type LabExplainedContract = {
  contractId: bigint;
  contractNumber: string;
  /** Rounded composite score from 0 to 100. */
  score: number;
  level: LabRiskLevel;
  factorBreakdowns: LabFactorBreakdown[];
  reasons: LabScoreReason[];
  restrictedContribution: number;
  scoringVersion: number;
  /** RFC 3339 instead of google.protobuf.Timestamp to keep fixtures readable. */
  calculatedAt: string;
};

/**
 * The server stores `score` as an int32 rounded from the unrounded sum of
 * contributions, so an honest payload can differ by at most 0.5. A small
 * epsilon absorbs floating-point error in the contributions themselves.
 */
export const EXPLANATION_TOLERANCE = 0.5;
const FLOAT_EPSILON = 1e-9;

export type FactorState = "contributing" | "zeroSignal" | "unavailable";

export function factorState(factor: LabFactorBreakdown): FactorState {
  if (!factor.available) return "unavailable";
  return factor.contribution > 0 ? "contributing" : "zeroSignal";
}

export type ExplanationViolation =
  | "sumMismatch"
  | "zeroContributionReason"
  | "unavailableContributes";

export type ExplanationCheck = {
  visibleSum: number;
  restricted: number;
  total: number;
  score: number;
  difference: number;
  violations: ExplanationViolation[];
};

/**
 * Checks the M5 invariant: visible contributions plus the restricted total
 * equal the score within EXPLANATION_TOLERANCE. Also flags two audited defects:
 * zero-contribution reasons and unavailable factors that still contribute.
 */
export function checkExplanation(
  contract: LabExplainedContract,
): ExplanationCheck {
  const visibleSum = contract.factorBreakdowns.reduce(
    (sum, factor) => sum + factor.contribution,
    0,
  );
  const total = visibleSum + contract.restrictedContribution;
  const difference = total - contract.score;
  const violations: ExplanationViolation[] = [];
  if (Math.abs(difference) > EXPLANATION_TOLERANCE + FLOAT_EPSILON) {
    violations.push("sumMismatch");
  }
  if (contract.reasons.some((reason) => reason.contribution <= 0)) {
    violations.push("zeroContributionReason");
  }
  if (
    contract.factorBreakdowns.some(
      (factor) => !factor.available && factor.contribution !== 0,
    )
  ) {
    violations.push("unavailableContributes");
  }
  return {
    visibleSum,
    restricted: contract.restrictedContribution,
    total,
    score: contract.score,
    difference,
    violations,
  };
}

export type WaterfallStep = {
  factor: string;
  start: number;
  end: number;
};

/** Cumulative steps for contributing factors, largest contribution first. */
export function waterfallSteps(
  factors: readonly LabFactorBreakdown[],
): WaterfallStep[] {
  let cursor = 0;
  return factors
    .filter((factor) => factorState(factor) === "contributing")
    .sort((a, b) => b.contribution - a.contribution)
    .map((factor) => {
      const start = cursor;
      cursor += factor.contribution;
      return { factor: factor.factor, start, end: cursor };
    });
}

// Synthetic fixtures. One contract seen by a full-access role, by a role that
// cannot see two relationship factors, and a payload reproducing the audited
// defect where hidden factors disappear without a restricted total.

const FULL_FACTORS: LabFactorBreakdown[] = [
  {
    factor: "low_competition",
    weight: 0.25,
    value: 100,
    contribution: 25,
    available: true,
    evidence: { case: "competition", value: { participantCount: 1 } },
  },
  {
    factor: "dumping_early_sum_increase",
    weight: 0.2,
    value: 90,
    contribution: 18,
    available: true,
    evidence: {
      case: "dumpingEarlySumIncrease",
      value: {
        dumpingPercent: 32.5,
        sumIncreasePercent: 18,
        daysToFirstIncrease: 21,
      },
    },
  },
  {
    factor: "link_concentration",
    weight: 0.2,
    value: 71,
    contribution: 14.2,
    available: true,
    evidence: {
      case: "linkConcentration",
      value: { sharePercent: 64, pairContractCount: 9 },
    },
  },
  {
    factor: "fragmentation_risk",
    weight: 0.15,
    value: 0,
    contribution: 0,
    available: true,
    evidence: { case: "fragmentation", value: { relatedContractCount: 1 } },
  },
  {
    factor: "shared_supplier_contacts",
    weight: 0.1,
    value: 80,
    contribution: 8,
    available: true,
    evidence: {
      case: "sharedSupplierContacts",
      value: { contactTypes: ["phone"], groupSize: 3 },
    },
  },
  {
    factor: "collusive_competition",
    weight: 0.1,
    value: 70,
    contribution: 7,
    available: true,
    evidence: {
      case: "collusiveCompetition",
      value: {
        jointTenderCount: 7,
        distinctWinnerCount: 2,
        winnerSwitchCount: 5,
      },
    },
  },
  {
    factor: "payment_without_act",
    weight: 0,
    value: 0,
    contribution: 0,
    available: false,
  },
  {
    factor: "anomalous_prepayment",
    weight: 0,
    value: 0,
    contribution: 0,
    available: false,
  },
];

const RESTRICTED_FACTORS = new Set([
  "shared_supplier_contacts",
  "collusive_competition",
]);

const REASONS: LabScoreReason[] = FULL_FACTORS.filter(
  (factor) => factor.contribution > 0 && !RESTRICTED_FACTORS.has(factor.factor),
)
  .sort((a, b) => b.contribution - a.contribution)
  .slice(0, 3)
  .map(({ factor, contribution, evidence }) => ({
    factor,
    contribution,
    evidence,
  }));

const BASE_CONTRACT = {
  contractId: 900_001n,
  contractNumber: "SYN-CONTRACT-0001",
  // Unrounded sum 72.2; the server rounds it to 72.
  score: 72,
  level: "RISK_LEVEL_MEDIUM",
  reasons: REASONS,
  scoringVersion: 2,
  calculatedAt: "2026-09-28T04:10:00Z",
} satisfies Partial<LabExplainedContract>;

const visibleForRestrictedRole = FULL_FACTORS.filter(
  (factor) => !RESTRICTED_FACTORS.has(factor.factor),
);

export const EXPLANATION_SCENARIOS = {
  full: {
    ...BASE_CONTRACT,
    factorBreakdowns: FULL_FACTORS,
    restrictedContribution: 0,
  },
  restricted: {
    ...BASE_CONTRACT,
    factorBreakdowns: visibleForRestrictedRole,
    restrictedContribution: 15,
  },
  inconsistent: {
    ...BASE_CONTRACT,
    factorBreakdowns: visibleForRestrictedRole,
    restrictedContribution: 0,
    reasons: [...REASONS, { factor: "fragmentation_risk", contribution: 0 }],
  },
} satisfies Record<string, LabExplainedContract>;

export type ExplanationScenario = keyof typeof EXPLANATION_SCENARIOS;
