import { RISK_BAND_THRESHOLDS } from "@/lib/risk-band";
import type { ScoreExplanation } from "@/lib/score-explanation";
import { formatSignedPoints, scoreSegments } from "@/lib/score-explanation";
import { cn } from "@/lib/utils";
import type { SuspiciousContractsCopy } from "./-suspicious-contracts.copy";
import { getFactorLabel } from "./-suspicious-contracts.view-model";

/** Two alternating shades keep neighbouring segments apart without hue. */
export function segmentShade(index: number) {
  return index % 2 === 0 ? "bg-foreground/75" : "bg-foreground/45";
}

/**
 * The score as one bar on a 0-100 scale: each contributing factor is a
 * segment in list order, the not-itemized part is hatched, and the marks
 * show the risk-level thresholds. The bar ends exactly at the score, so it
 * is a picture of the same sum the list below adds up.
 */
export function ScoreComposition({
  explanation,
  copy,
}: {
  explanation: ScoreExplanation;
  copy: SuspiciousContractsCopy;
}) {
  const segments = scoreSegments(explanation);
  const thresholds = [
    { value: RISK_BAND_THRESHOLDS.medium, label: copy.risks.medium },
    { value: RISK_BAND_THRESHOLDS.high, label: copy.risks.high },
  ];
  const description = segments
    .map(
      (segment) =>
        `${segment.factor ? getFactorLabel(segment.factor, copy) : copy.unlistedSegment} ${formatSignedPoints(segment.end - segment.start)}`,
    )
    .join(", ");

  return (
    <figure className="flex flex-col gap-1.5">
      <div
        role="img"
        aria-label={`${copy.composition}: ${description}. ${copy.riskScore} ${explanation.score}`}
        className="relative h-3 w-full rounded-sm bg-muted"
      >
        {segments.map((segment, index) => (
          <div
            key={segment.factor ?? "unlisted"}
            title={`${segment.factor ? getFactorLabel(segment.factor, copy) : copy.unlistedSegment} ${formatSignedPoints(segment.end - segment.start)}`}
            className={cn(
              "absolute inset-y-0 border-r-2 border-background first:rounded-l-sm",
              segment.factor
                ? segmentShade(index)
                : "bg-[repeating-linear-gradient(135deg,var(--muted-foreground)_0_2px,transparent_2px_5px)] opacity-60",
            )}
            style={{
              left: `${segment.start}%`,
              width: `${Math.max(0, segment.end - segment.start)}%`,
            }}
          />
        ))}
        {thresholds.map((threshold) => (
          <div
            key={threshold.value}
            aria-hidden="true"
            title={threshold.label}
            className="absolute -top-1 -bottom-1 w-px bg-foreground/70"
            style={{ left: `${threshold.value}%` }}
          />
        ))}
      </div>
      <div
        aria-hidden="true"
        className="relative h-4 text-[11px] text-muted-foreground"
      >
        <span className="absolute left-0">0</span>
        {thresholds.map((threshold) => (
          <span
            key={threshold.value}
            className="absolute -translate-x-1/2 whitespace-nowrap"
            style={{ left: `${threshold.value}%` }}
          >
            {threshold.value}
          </span>
        ))}
        <span className="absolute right-0">100</span>
      </div>
      <figcaption className="text-xs text-muted-foreground">
        {copy.compositionHint}
      </figcaption>
    </figure>
  );
}
