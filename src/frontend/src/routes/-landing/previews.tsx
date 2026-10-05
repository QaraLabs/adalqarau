import type { ReactNode } from "react";
import { formatCurrency, formatNumber } from "@/lib/formatters";
import { cn } from "@/lib/utils";
import { m } from "@/paraglide/messages.js";

/*
 * Static previews of the analyst workspace for the landing page. They mirror
 * the real screens with synthetic numbers, so they must stay consistent with
 * the product rules they illustrate: bands follow the 60/80 score thresholds
 * and factor contributions add up to the score shown.
 */

type Band = "high" | "medium" | "low";

const BAND_TONE = {
  high: "text-red-700 before:bg-red-500 dark:text-red-400",
  medium: "text-amber-700 before:bg-amber-500 dark:text-amber-400",
  low: "text-emerald-700 before:bg-emerald-500 dark:text-emerald-400",
} satisfies Record<Band, string>;

function bandLabel(band: Band) {
  return {
    high: m.suspicious_contracts_risk_high,
    medium: m.suspicious_contracts_risk_medium,
    low: m.suspicious_contracts_risk_low,
  }[band]();
}

/** Coloured dot plus text; colour is reserved for risk levels. */
function BandMark({ band, children }: { band: Band; children: ReactNode }) {
  return (
    <span
      className={cn(
        "inline-flex items-center gap-1.5 font-medium whitespace-nowrap tabular-nums before:size-1.5 before:shrink-0 before:rounded-full before:content-['']",
        BAND_TONE[band],
      )}
    >
      {children}
    </span>
  );
}

/** Frame shared by every preview: a flat panel, no shadow. */
export function PreviewFrame({
  className,
  children,
}: {
  className?: string;
  children: ReactNode;
}) {
  return (
    <div
      aria-hidden="true"
      className={cn(
        "overflow-hidden rounded-xl border border-border bg-card text-card-foreground select-none",
        className,
      )}
    >
      {children}
    </div>
  );
}

const QUEUE_BANDS = [
  { band: "high", count: 128 },
  { band: "medium", count: 412 },
  { band: "low", count: 3120 },
] as const;

const QUEUE_ROWS = [
  {
    score: 91,
    band: "high",
    subject: m.landing_preview_subject_school,
    factor: m.suspicious_contracts_factor_low_competition,
    amount: 1_240_000_000,
  },
  {
    score: 86,
    band: "high",
    subject: m.landing_preview_subject_road,
    factor: m.suspicious_contracts_factor_link_concentration,
    amount: 865_300_000,
  },
  {
    score: 78,
    band: "medium",
    subject: m.landing_preview_subject_medical,
    factor: m.suspicious_contracts_factor_dumping_early_sum_increase,
    amount: 312_450_000,
  },
  {
    score: 64,
    band: "medium",
    subject: m.landing_preview_subject_yard,
    factor: m.suspicious_contracts_factor_direct_award_concentration,
    amount: 98_700_000,
  },
  {
    score: 52,
    band: "low",
    subject: m.landing_preview_subject_catering,
    factor: m.suspicious_contracts_factor_collusive_competition,
    amount: 41_200_000,
  },
] as const;

export function QueuePreview() {
  return (
    <div className="p-5 sm:p-8">
      <p className="text-lg font-semibold tracking-tight">
        {m.landing_preview_queue_title()}
      </p>
      <p className="mt-1 text-sm text-muted-foreground">
        {m.landing_preview_queue_description()}
      </p>

      <div className="mt-6 grid grid-cols-3 gap-2 sm:gap-3">
        {QUEUE_BANDS.map((item) => (
          <div
            key={item.band}
            className="rounded-lg border border-border p-3 sm:p-4"
          >
            <p className="text-xs sm:text-sm">
              <BandMark band={item.band}>{bandLabel(item.band)}</BandMark>
            </p>
            <p className="mt-2 text-xl font-semibold tracking-tight tabular-nums sm:text-3xl">
              {formatNumber(item.count)}
            </p>
          </div>
        ))}
      </div>

      <div className="mt-6 grid grid-cols-[3rem_minmax(0,1fr)] gap-x-4 text-xs text-muted-foreground sm:grid-cols-[3rem_minmax(0,1fr)_auto]">
        <span>{m.landing_preview_column_score()}</span>
        <span>{m.landing_preview_column_contract()}</span>
        <span className="hidden text-end sm:block">
          {m.landing_preview_column_amount()}
        </span>
      </div>
      <ul className="mt-2 divide-y divide-border">
        {QUEUE_ROWS.map((row) => (
          <li
            key={row.score}
            className="grid grid-cols-[3rem_minmax(0,1fr)] items-baseline gap-x-4 py-3 sm:grid-cols-[3rem_minmax(0,1fr)_auto]"
          >
            <span className="text-sm">
              <BandMark band={row.band}>{row.score}</BandMark>
            </span>
            <span className="min-w-0">
              <span className="block truncate font-medium">
                {row.subject()}
              </span>
              <span className="mt-0.5 block truncate text-sm text-muted-foreground">
                {row.factor()}
              </span>
            </span>
            <span className="hidden text-sm tabular-nums sm:block">
              {formatCurrency(row.amount)}
            </span>
          </li>
        ))}
      </ul>
    </div>
  );
}

// Contributions sum to the score (30 + 25 + 16 + 12 = 83).
const SCORE = 83;
const SCORE_FACTORS = [
  {
    name: m.suspicious_contracts_factor_low_competition,
    points: 30,
    tone: "bg-foreground",
  },
  {
    name: m.suspicious_contracts_factor_link_concentration,
    points: 25,
    tone: "bg-foreground/60",
  },
  {
    name: m.suspicious_contracts_factor_dumping_early_sum_increase,
    points: 16,
    tone: "bg-foreground/35",
  },
  {
    name: m.landing_preview_score_other,
    points: 12,
    tone: "bg-foreground/15",
  },
] as const;

export function ScorePreview() {
  return (
    <div className="p-5 sm:p-8">
      <div className="flex items-start justify-between gap-4">
        <div>
          <p className="text-sm text-muted-foreground">
            {m.landing_preview_score_title()}
          </p>
          <p className="mt-1 text-4xl font-semibold tracking-tight tabular-nums">
            {SCORE}
          </p>
        </div>
        <span className="text-sm">
          <BandMark band="high">{bandLabel("high")}</BandMark>
        </span>
      </div>

      <div className="relative mt-6">
        <div className="flex h-2.5 gap-0.5 overflow-hidden rounded-full bg-muted">
          {SCORE_FACTORS.map((factor) => (
            <span
              key={factor.points}
              className={factor.tone}
              style={{ width: `${factor.points}%` }}
            />
          ))}
        </div>
        {[60, 80].map((threshold) => (
          <span
            key={threshold}
            className="absolute -top-1 h-4.5 w-px bg-foreground/70"
            style={{ left: `${threshold}%` }}
          />
        ))}
        <div className="relative mt-2 h-4 text-xs text-muted-foreground tabular-nums">
          {[0, 60, 80, 100].map((tick) => (
            <span
              key={tick}
              className={cn(
                "absolute",
                tick === 0 && "left-0",
                tick === 100 && "right-0",
                tick !== 0 && tick !== 100 && "-translate-x-1/2",
              )}
              style={tick !== 0 && tick !== 100 ? { left: `${tick}%` } : {}}
            >
              {tick}
            </span>
          ))}
        </div>
      </div>

      <ul className="mt-6 space-y-3">
        {SCORE_FACTORS.map((factor) => (
          <li key={factor.points} className="flex items-center gap-3 text-sm">
            <span className={cn("size-2.5 shrink-0 rounded-xs", factor.tone)} />
            <span className="min-w-0 flex-1 truncate">{factor.name()}</span>
            <span className="font-medium tabular-nums">+{factor.points}</span>
          </li>
        ))}
      </ul>
    </div>
  );
}

const ORG_TREND = [
  { year: 2021, score: 48 },
  { year: 2022, score: 55 },
  { year: 2023, score: 63 },
  { year: 2024, score: 58 },
  { year: 2025, score: 72 },
] as const;

export function OrganizationPreview() {
  const metrics = [
    {
      label: m.landing_preview_org_risk_index(),
      value: <BandMark band="medium">72</BandMark>,
    },
    { label: m.landing_preview_org_signals(), value: 57 },
    { label: m.landing_preview_org_queued(), value: 9 },
  ];

  return (
    <div className="p-5 sm:p-8">
      <p className="text-lg font-semibold tracking-tight">
        {m.landing_preview_org_name()}
      </p>
      <p className="mt-1 font-mono text-sm text-muted-foreground">
        {m.landing_preview_org_bin({ value: "1903•••••500" })}
      </p>

      <dl className="mt-6 grid grid-cols-3 gap-3">
        {metrics.map((metric) => (
          <div
            key={metric.label}
            className="flex flex-col justify-between rounded-lg border border-border p-4"
          >
            <dt className="text-xs leading-snug text-muted-foreground">
              {metric.label}
            </dt>
            <dd className="mt-2 text-2xl font-semibold tracking-tight tabular-nums">
              {metric.value}
            </dd>
          </div>
        ))}
      </dl>

      <p className="mt-6 text-sm text-muted-foreground">
        {m.landing_preview_org_trend()}
      </p>
      {/* Scores on a fixed 0–100 scale, like the real risk trend. */}
      <div className="mt-3 flex h-32 items-end gap-6 border-b border-border">
        {ORG_TREND.map((point, index) => (
          <span
            key={point.year}
            className={cn(
              "flex-1 rounded-t-sm",
              index === ORG_TREND.length - 1
                ? "bg-foreground"
                : "bg-foreground/20",
            )}
            style={{ height: `${point.score}%` }}
          />
        ))}
      </div>
      <div className="mt-2 flex gap-6 text-xs text-muted-foreground tabular-nums">
        {ORG_TREND.map((point) => (
          <span key={point.year} className="flex-1 text-center">
            {point.year}
          </span>
        ))}
      </div>
    </div>
  );
}
