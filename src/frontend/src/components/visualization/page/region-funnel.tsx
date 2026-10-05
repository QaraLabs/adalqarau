import { useMemo } from "react";
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@/components/ui/card";
import { formatNumber } from "@/lib/formatters";
import type { FunnelStatus } from "@/lib/funnel";
import { summarizeFunnel } from "@/lib/funnel";
import type { RateRow } from "@/lib/indicator-rates";
import { m } from "@/paraglide/messages.js";
import type { RateCopy } from "./rate-copy";
import { buildRegionFunnelChart, formatRate } from "./rate-charts";
import { EChart } from "./visualization-shared";

/** Fewer units than this give no meaningful spread estimate. */
const MIN_FUNNEL_UNITS = 3;

const OUTSIDE_STATUSES: readonly Exclude<FunnelStatus, "within">[] = [
  "above998",
  "above95",
  "below95",
];

function statusLabel(status: Exclude<FunnelStatus, "within">) {
  if (status === "above998") return m.visualization_funnel_above998();
  if (status === "above95") return m.visualization_funnel_above95();
  return m.visualization_funnel_below95();
}

/**
 * M2: region rates against funnel limits that account for base size and for
 * the spread between regions. Shown only for indicators with a valid base.
 * The regions outside the limits are also listed as text, so the result
 * does not depend on reading the chart.
 */
export function RegionFunnel({
  rows,
  labels,
  rateCopy,
  title,
}: {
  rows: readonly RateRow[];
  labels: ReadonlyMap<number, string>;
  rateCopy: RateCopy;
  title: string;
}) {
  const summary = useMemo(
    () =>
      summarizeFunnel(
        rows
          .filter(
            (row) => row.count != null && row.base != null && row.key !== 0,
          )
          .map((row) => ({
            id: String(row.key),
            n: row.base ?? 0,
            k: row.count ?? 0,
          })),
      ),
    [rows],
  );
  const units = useMemo(
    () =>
      summary.units.map((unit) => ({
        ...unit,
        label: labels.get(Number(unit.id)) ?? unit.id,
      })),
    [labels, summary.units],
  );
  const option = useMemo(
    () =>
      units.length >= MIN_FUNNEL_UNITS
        ? buildRegionFunnelChart(
            units,
            summary.p0,
            summary.dispersion.tau2,
            rateCopy.chart,
          )
        : null,
    [rateCopy.chart, summary, units],
  );
  const phi = formatNumber(Number(summary.dispersion.phi.toFixed(1)));

  return (
    <Card>
      <CardHeader>
        <CardTitle>{title}</CardTitle>
        <CardDescription className="space-y-1">
          <span className="block">{m.visualization_funnel_description()}</span>
          {option ? (
            <>
              <span className="block">
                {m.visualization_funnel_pooled({
                  rate: formatRate(summary.p0 * 1000),
                })}
              </span>
              <span className="block">
                {summary.dispersion.overdispersed
                  ? m.visualization_funnel_overdispersed({ phi })
                  : m.visualization_funnel_dispersion_ok({ phi })}
              </span>
            </>
          ) : null}
        </CardDescription>
      </CardHeader>
      <CardContent className="space-y-4">
        {option ? (
          <>
            <EChart
              option={option}
              className="w-full"
              style={{ height: "420px" }}
              ariaLabel={title}
            />
            <OutsideList units={units} />
            <p className="text-xs text-muted-foreground">
              {m.visualization_funnel_caveat()}
            </p>
          </>
        ) : (
          <p className="text-sm text-muted-foreground">
            {m.visualization_funnel_too_few()}
          </p>
        )}
      </CardContent>
    </Card>
  );
}

function OutsideList({
  units,
}: {
  units: readonly {
    id: string;
    label: string;
    rate: number;
    n: number;
    status: FunnelStatus;
  }[];
}) {
  const groups = OUTSIDE_STATUSES.map((status) => ({
    status,
    units: units
      .filter((unit) => unit.status === status)
      .sort((a, b) => b.rate - a.rate),
  })).filter((group) => group.units.length > 0);

  if (groups.length === 0) {
    return (
      <p className="text-sm text-muted-foreground">
        {m.visualization_funnel_all_within()}
      </p>
    );
  }
  return (
    <div className="grid gap-4 sm:grid-cols-3">
      {groups.map((group) => (
        <div key={group.status} className="min-w-0 space-y-1">
          <h4 className="text-xs font-medium text-muted-foreground">
            {statusLabel(group.status)}
          </h4>
          <ul className="space-y-0.5 text-sm">
            {group.units.map((unit) => (
              <li key={unit.id} className="tabular-nums">
                {m.visualization_funnel_unit({
                  region: unit.label,
                  rate: formatRate(unit.rate * 1000),
                  base: formatNumber(unit.n),
                })}
              </li>
            ))}
          </ul>
        </div>
      ))}
    </div>
  );
}
