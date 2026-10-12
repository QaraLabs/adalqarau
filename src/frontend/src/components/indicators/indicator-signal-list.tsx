import type { ReactNode } from "react";
import { Link } from "@tanstack/react-router";
import { ChevronRight } from "lucide-react";
import { Skeleton } from "@/components/ui/skeleton";
import { formatNumber } from "@/lib/formatters";
import { getIndicatorDrilldown } from "@/lib/indicator-drilldown";
import { getIndicatorRule } from "@/lib/indicator-evidence";
import type { IndicatorYearCount } from "@/lib/overview";
import type { IndicatorFamily } from "@/lib/product-catalog";
import { cn } from "@/lib/utils";
import { m } from "@/paraglide/messages.js";
import { getLocale } from "@/paraglide/runtime.js";

type IndicatorSignalGroup = {
  family: IndicatorFamily;
  rows: IndicatorYearCount[];
};

/**
 * Indicator findings for one year, grouped by family. Each row opens the
 * indicator list under the same year. Counts are shown side by side but never
 * as bars or totals, because every indicator counts a different unit.
 */
export function IndicatorSignalList({
  groups,
  year,
  loading,
  detailed = false,
}: {
  groups: readonly IndicatorSignalGroup[];
  year: number | undefined;
  loading: boolean;
  /**
   * Catalog layout: one bordered block per family, with the rule summary and
   * a methodology link on every row.
   */
  detailed?: boolean;
}) {
  return (
    <div
      className={cn(
        detailed
          ? "flex flex-col gap-8"
          : "grid gap-x-8 gap-y-6 md:grid-cols-2",
      )}
    >
      {groups.map((group) => (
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
  );
}

function IndicatorSignalRow({
  row,
  year,
  loading,
  detailed,
}: {
  row: IndicatorYearCount;
  year: number | undefined;
  loading: boolean;
  detailed: boolean;
}) {
  const { indicator, count, previous } = row;
  const drilldown = getIndicatorDrilldown(indicator.analyticsKey, { year });
  const label = indicator.message();
  const note =
    count === undefined && !loading
      ? m.overview_indicators_not_in_summary()
      : drilldown.dropped.length > 0
        ? m.visualization_drill_broader()
        : null;
  const counts = (
    <span className="flex shrink-0 flex-col items-end">
      {loading ? (
        <Skeleton className="h-5 w-12" />
      ) : (
        <span
          className={cn(
            "font-medium tabular-nums",
            detailed ? "text-base" : "text-sm",
          )}
        >
          {count === undefined ? m.common_none() : formatNumber(count)}
        </span>
      )}
      {!loading && year != null && previous !== undefined ? (
        <span className="text-xs text-muted-foreground tabular-nums">
          {m.overview_indicators_previous({
            year: year - 1,
            count: formatNumber(previous),
          })}
        </span>
      ) : null}
    </span>
  );

  if (detailed) {
    return (
      <li className="relative flex items-start gap-4 px-4 py-4 transition-colors hover:bg-muted/40 sm:gap-8">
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
            {getIndicatorRule(indicator.key, getLocale())}
          </p>
          {note ? (
            <p className="text-xs text-muted-foreground">{note}</p>
          ) : null}
          <Link
            to="/faq"
            hash={indicator.key}
            className="relative z-10 mt-1 w-fit text-xs text-link"
          >
            {m.indicator_layout_rule_link()}
          </Link>
        </div>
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
        <span className="min-w-0 flex-1">
          <span className="block truncate text-sm">{label}</span>
          {note ? (
            <span className="block truncate text-xs text-muted-foreground">
              {note}
            </span>
          ) : null}
        </span>
        {counts}
        <ChevronRight className="size-4 shrink-0 text-muted-foreground" />
      </DrilldownLink>
    </li>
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
