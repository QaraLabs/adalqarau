import { Link } from "@tanstack/react-router";
import { BookOpen, ChevronRight } from "lucide-react";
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
  /** Adds the rule summary and a methodology link to every row. */
  detailed?: boolean;
}) {
  return (
    <div
      className={cn(
        "grid gap-x-8 gap-y-6",
        detailed ? "lg:grid-cols-2" : "md:grid-cols-2",
      )}
    >
      {groups.map((group) => (
        <section key={group.family} className="min-w-0">
          <h3 className="mb-1 px-2 text-xs font-medium text-muted-foreground">
            {group.rows[0]?.indicator.group()}
          </h3>
          <ul className="flex flex-col">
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
  const Icon = indicator.icon;
  const drilldown = getIndicatorDrilldown(indicator.analyticsKey, { year });
  const label = indicator.message();
  const content = (
    <>
      <Icon className="size-4 shrink-0 text-muted-foreground" />
      <span className="min-w-0 flex-1">
        <span className="block truncate text-sm">{label}</span>
        {count === undefined && !loading ? (
          <span className="block truncate text-xs text-muted-foreground">
            {m.overview_indicators_not_in_summary()}
          </span>
        ) : drilldown.dropped.length > 0 ? (
          <span className="block truncate text-xs text-muted-foreground">
            {m.visualization_drill_broader()}
          </span>
        ) : null}
      </span>
      <span className="flex shrink-0 flex-col items-end">
        {loading ? (
          <Skeleton className="h-5 w-12" />
        ) : (
          <span className="text-sm font-medium tabular-nums">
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
      <ChevronRight className="size-4 shrink-0 text-muted-foreground" />
    </>
  );
  const linkClassName =
    "flex min-h-11 items-center gap-3 rounded-md px-2 py-1.5 transition-colors hover:bg-muted/60 focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none";

  return (
    <li className={cn(detailed && "border-b border-border/60 py-1")}>
      {drilldown.to === "/indicators/roadmap-signals" ? (
        <Link
          to={drilldown.to}
          search={drilldown.search}
          className={linkClassName}
        >
          {content}
        </Link>
      ) : (
        <Link
          to={drilldown.to}
          search={drilldown.search}
          className={linkClassName}
        >
          {content}
        </Link>
      )}
      {detailed ? (
        <div className="flex flex-col gap-1 pr-2 pb-2 pl-9">
          <p className="line-clamp-3 text-xs text-muted-foreground">
            {getIndicatorRule(indicator.key, getLocale())}
          </p>
          <Link
            to="/faq"
            hash={indicator.key}
            className="inline-flex w-fit items-center gap-1 text-xs text-muted-foreground underline-offset-4 hover:text-foreground hover:underline"
          >
            <BookOpen className="size-3.5" />
            {m.indicator_layout_rule_link()}
          </Link>
        </div>
      ) : null}
    </li>
  );
}
