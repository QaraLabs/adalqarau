import type { ReactNode } from "react";
import { Link } from "@tanstack/react-router";
import { ChevronRight } from "lucide-react";
import { IndicatorCode } from "@/components/indicators/indicator-code";
import { IndicatorMethodLink } from "@/components/indicators/indicator-method-link";
import { Skeleton } from "@/components/ui/skeleton";
import { formatNumber } from "@/lib/formatters";
import { getIndicatorDrilldown } from "@/lib/indicator-drilldown";
import { getIndicatorRule } from "@/lib/indicator-evidence";
import type { IndicatorYearCount, IndicatorYearPoint } from "@/lib/overview";
import type { IndicatorFamily } from "@/lib/product-catalog";
import { sparklineGeometry } from "@/lib/sparkline";
import { cn } from "@/lib/utils";
import { m } from "@/paraglide/messages.js";
import { getLocale } from "@/paraglide/runtime.js";

type IndicatorSignalGroup = {
  family: IndicatorFamily;
  rows: IndicatorYearCount[];
};

/**
 * Indicator findings for one year, grouped by family. Each row opens the
 * indicator list under the same year and draws the indicator's own findings
 * by year. Every trend has its own scale and counts are never totalled or
 * drawn against each other, because every indicator counts a different unit.
 */
export function IndicatorSignalList({
  groups,
  year,
  loading,
  detailed = false,
}: {
  groups: readonly IndicatorSignalGroup[];
  year: number;
  loading: boolean;
  /**
   * Catalog layout: one bordered block per family listing every indicator,
   * with the rule summary and a methodology link on every row. The default
   * layout lists only indicators that need attention in the selected year.
   */
  detailed?: boolean;
}) {
  const rows = groups.flatMap((group) => group.rows);
  const summarized = rows.filter((row) => row.count !== undefined);
  const quiet = summarized.filter((row) => row.count === 0);
  const yearIsEmpty =
    !loading && summarized.length > 0 && quiet.length === summarized.length;
  const hasAnySignals = rows.some((row) =>
    row.series.some((point) => (point.count ?? 0) > 0),
  );
  const emptyNote = yearIsEmpty ? (
    <p className="rounded-md border border-dashed px-4 py-3 text-sm text-muted-foreground">
      {hasAnySignals
        ? m.overview_indicators_empty_year({ year })
        : m.overview_indicators_empty_all()}
    </p>
  ) : null;

  // A year without findings would otherwise be a wall of zeros.
  const visibleGroups =
    detailed || loading
      ? groups
      : groups
          .map((group) => ({
            ...group,
            rows: group.rows.filter((row) => row.count !== 0),
          }))
          .filter((group) => group.rows.length > 0);

  return (
    <div className="flex flex-col gap-4">
      {emptyNote}
      <div
        className={cn(
          detailed
            ? "flex flex-col gap-8"
            : "grid gap-x-8 gap-y-6 md:grid-cols-2",
        )}
      >
        {visibleGroups.map((group) => (
          <section key={group.family} className="min-w-0">
            <h3
              className={cn(
                detailed
                  ? "mb-3 text-base font-semibold"
                  : "mb-1 px-2 text-xs font-medium text-muted-foreground",
              )}
            >
              {group.rows[0]?.indicator.group()}
            </h3>
            <ul
              className={cn(
                "flex flex-col",
                detailed && "divide-y overflow-hidden rounded-lg border",
              )}
            >
              {group.rows.map((row) => (
                <IndicatorSignalRow
                  key={row.indicator.key}
                  row={row}
                  year={year}
                  loading={loading}
                  detailed={detailed}
                />
              ))}
            </ul>
          </section>
        ))}
      </div>
      {!detailed && !loading && !yearIsEmpty && quiet.length > 0 ? (
        <p className="px-2 text-xs text-muted-foreground">
          {m.overview_indicators_quiet({
            year,
            count: quiet.length,
            total: summarized.length,
          })}
        </p>
      ) : null}
    </div>
  );
}

function IndicatorSignalRow({
  row,
  year,
  loading,
  detailed,
}: {
  row: IndicatorYearCount;
  year: number;
  loading: boolean;
  detailed: boolean;
}) {
  const { indicator, count, previous, series } = row;
  const drilldown = getIndicatorDrilldown(indicator.analyticsKey, { year });
  const label = indicator.message();
  const note =
    count === undefined && !loading
      ? m.overview_indicators_not_in_summary()
      : drilldown.dropped.length > 0
        ? m.visualization_drill_broader()
        : null;
  const counts = (
    <span className="flex w-28 shrink-0 flex-col items-end whitespace-nowrap">
      {loading ? (
        <Skeleton className="h-5 w-12" />
      ) : (
        <span
          className={cn(
            "font-medium tabular-nums",
            detailed ? "text-base" : "text-sm",
            count === 0 && "text-muted-foreground",
          )}
        >
          {count === undefined ? m.common_none() : formatNumber(count)}
        </span>
      )}
      {!loading && previous !== undefined ? (
        <span className="text-xs text-muted-foreground tabular-nums">
          {m.overview_indicators_previous({
            year: year - 1,
            count: formatNumber(previous),
          })}
        </span>
      ) : null}
    </span>
  );
  const trend = loading ? (
    <Skeleton className="hidden h-7 w-24 shrink-0 sm:block" />
  ) : count === undefined ? null : (
    <IndicatorTrend
      series={series}
      year={year}
      className="hidden shrink-0 sm:block"
    />
  );

  if (detailed) {
    const rule = getIndicatorRule(indicator.key, getLocale());
    return (
      <li className="relative flex items-start gap-3 px-4 py-4 transition-colors hover:bg-muted/40 sm:gap-6">
        <IndicatorCode code={indicator.code} />
        <div className="flex min-w-0 flex-1 flex-col gap-1">
          {/* The title link stretches over the row; the methodology link
              sits above it so both stay reachable. */}
          <DrilldownLink
            drilldown={drilldown}
            className="w-fit max-w-full text-sm font-medium after:absolute after:inset-0 focus-visible:outline-none focus-visible:after:ring-2 focus-visible:after:ring-ring focus-visible:after:ring-inset"
          >
            {label}
          </DrilldownLink>
          <p className="max-w-2xl text-sm text-muted-foreground">
            {rule.rule}
            {rule.signal ? (
              <>
                {" "}
                <span className="text-foreground">
                  {m.indicator_layout_signal()}:
                </span>{" "}
                {rule.signal}
              </>
            ) : null}
          </p>
          {note ? (
            <p className="text-xs text-muted-foreground">{note}</p>
          ) : null}
          <IndicatorMethodLink
            indicator={indicator.key}
            className="relative z-10 mt-1 w-fit text-xs text-link"
          >
            {m.indicator_layout_rule_link()}
          </IndicatorMethodLink>
        </div>
        {trend}
        {counts}
        <ChevronRight className="mt-1 size-4 shrink-0 text-muted-foreground" />
      </li>
    );
  }

  return (
    <li>
      <DrilldownLink
        drilldown={drilldown}
        className="flex min-h-11 items-center gap-3 rounded-md px-2 py-1.5 transition-colors hover:bg-muted/60 focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none"
      >
        <IndicatorCode code={indicator.code} />
        <span className="min-w-0 flex-1">
          <span className="block text-sm">{label}</span>
          {note ? (
            <span className="block text-xs text-muted-foreground">{note}</span>
          ) : null}
        </span>
        {trend}
        {counts}
        <ChevronRight className="size-4 shrink-0 text-muted-foreground" />
      </DrilldownLink>
    </li>
  );
}

const TREND_WIDTH = 96;
const TREND_HEIGHT = 28;
const TREND_PADDING = 4;

/**
 * One indicator's findings by year as a small line on its own zero-based
 * scale, with the selected year marked. It shows the shape of the indicator's
 * own history only; heights are not comparable between rows.
 */
function IndicatorTrend({
  series,
  year,
  className,
}: {
  series: readonly IndicatorYearPoint[];
  year: number;
  className?: string;
}) {
  const { points, segments } = sparklineGeometry(
    series.map((point) => point.count),
    TREND_WIDTH,
    TREND_HEIGHT,
    TREND_PADDING,
  );
  const selected = points[series.findIndex((point) => point.year === year)];
  const baseline = TREND_HEIGHT - TREND_PADDING;

  return (
    <svg
      role="img"
      aria-label={m.overview_indicators_trend_label({
        values: series
          .filter((point) => point.count !== undefined)
          .map((point) => `${point.year} — ${formatNumber(point.count ?? 0)}`)
          .join(", "),
      })}
      viewBox={`0 0 ${TREND_WIDTH} ${TREND_HEIGHT}`}
      width={TREND_WIDTH}
      height={TREND_HEIGHT}
      className={cn("overflow-visible", className)}
    >
      <line
        x1={TREND_PADDING}
        x2={TREND_WIDTH - TREND_PADDING}
        y1={baseline}
        y2={baseline}
        className="stroke-border"
      />
      {segments.map((segment) =>
        segment.length === 1 ? (
          <circle
            key={segment[0].x}
            cx={segment[0].x}
            cy={segment[0].y}
            r={1.5}
            className="fill-muted-foreground"
          />
        ) : (
          <polyline
            key={segment[0].x}
            points={segment.map((point) => `${point.x},${point.y}`).join(" ")}
            fill="none"
            strokeWidth={1.5}
            strokeLinecap="round"
            strokeLinejoin="round"
            className="stroke-muted-foreground"
          />
        ),
      )}
      {selected ? (
        <circle
          cx={selected.x}
          cy={selected.y}
          r={3}
          strokeWidth={1.5}
          className="fill-chart-1 stroke-background"
        />
      ) : null}
    </svg>
  );
}

function DrilldownLink({
  drilldown,
  className,
  children,
}: {
  drilldown: ReturnType<typeof getIndicatorDrilldown>;
  className: string;
  children: ReactNode;
}) {
  // The branches look alike, but each narrows the drill-down to one route so
  // its search stays type-checked.
  return drilldown.to === "/indicators/roadmap-signals" ? (
    <Link to={drilldown.to} search={drilldown.search} className={className}>
      {children}
    </Link>
  ) : (
    <Link to={drilldown.to} search={drilldown.search} className={className}>
      {children}
    </Link>
  );
}
