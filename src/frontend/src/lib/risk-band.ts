export const RISK_BANDS = ["high", "medium", "low"] as const;
export type RiskBand = (typeof RISK_BANDS)[number];

/**
 * Lower score bounds of the suspicious-contract risk bands.
 *
 * The server assigns `risk_level` to every scored contract and filters by it,
 * so screens must display and filter by that value instead of deriving a band
 * from the score. These numbers mirror `suspicious_contracts.score.thresholds`
 * in the backend config and are used only to describe the bands. If the
 * backend thresholds change, this copy must change with them.
 */
export const RISK_BAND_THRESHOLDS = { high: 80, medium: 60 } as const;

/**
 * Band of a score the server never computed, such as the score a contract
 * would have without one factor. Real contracts must show the server band;
 * this is only for hypothetical scores, and uses the same thresholds.
 */
export function bandForHypotheticalScore(score: number): RiskBand {
  if (score >= RISK_BAND_THRESHOLDS.high) return "high";
  if (score >= RISK_BAND_THRESHOLDS.medium) return "medium";
  return "low";
}

/** Parses the server `risk_level` string. Unknown values stay unknown. */
export function parseRiskBand(level: string | null | undefined) {
  const normalized = level?.trim().toLowerCase();
  return RISK_BANDS.find((band) => band === normalized);
}
