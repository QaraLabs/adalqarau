import { Link } from "@tanstack/react-router";
import { ArrowRight, Info } from "lucide-react";
import { useMemo } from "react";
import { Button } from "@/components/ui/button";
import {
  Card,
  CardContent,
  CardDescription,
  CardFooter,
  CardHeader,
  CardTitle,
} from "@/components/ui/card";
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select";
import { formatNumber, formatTimestamp } from "@/lib/formatters";
import type { DrilldownFilters } from "@/lib/indicator-drilldown";
import { getIndicatorDrilldown } from "@/lib/indicator-drilldown";
import type { RateContract, RateRow } from "@/lib/indicator-rates";
import { getRateContract } from "@/lib/indicator-rates";
import type { IndicatorAnalyticsKey } from "@/lib/product-catalog";
import { cn } from "@/lib/utils";
import { m } from "@/paraglide/messages.js";
import type { RateCopy } from "./rate-copy";
import { buildCountRateYearChart, formatRate } from "./rate-charts";
import { getRateCopy } from "./rate-copy";
import { EChart } from "./visualization-shared";

/** States what the dashboard timestamp means: aggregate change time. */
export function AggregatesFreshness({
  lastUpdated,
}: {
  lastUpdated: { seconds?: bigint; nanos?: number } | undefined;
}) {
  if (!lastUpdated?.seconds) return null;
  return (
    <p className="text-xs text-muted-foreground">
      {m.visualization_freshness({ time: formatTimestamp(lastUpdated) })}
    </p>
  );
}

/** Stands in for a rate panel when the indicator has no valid base. */
export function RateUnavailablePanel({
  rateCopy,
  className,
}: {
  rateCopy: RateCopy;
  className?: string;
}) {
  return (
    <div
      className={cn(
        "flex flex-col justify-center gap-1 rounded-md border border-dashed px-3 py-2 text-xs text-muted-foreground",
        className,
      )}
    >
      <p className="font-medium text-foreground">
        {m.visualization_rate_unavailable()}
      </p>
      {rateCopy.unavailableReasons.map((reason) => (
        <p key={reason}>{reason}</p>
      ))}
    </div>
  );
}

/** Count, base, and rate for one category, with the rate only when valid. */
export function RateRowSummary({
  row,
  label,
  contract,
  rateCopy,
}: {
  row: RateRow | undefined;
  label: string;
  contract: RateContract;
  rateCopy: RateCopy;
}) {
  const count = row?.count;
  return (
    <div className="space-y-0.5 text-sm">
      <p>
        {m.visualization_year_summary({
          unit: rateCopy.unit,
          year: label,
          count: count == null ? m.visualization_no_row() : formatNumber(count),
        })}
      </p>
      {contract.status === "available" && rateCopy.base ? (
        <p className="text-muted-foreground">
          {row?.rate == null
            ? m.visualization_rate_unavailable()
            : m.visualization_normalized_tooltip_value({
                value: formatRate(row.rate),
                base: rateCopy.base,
              })}
          {row?.base != null
            ? ` (${m.visualization_base_label()}: ${formatNumber(row.base)})`
            : null}
        </p>
      ) : (
        <p className="text-muted-foreground">
          {m.visualization_rate_unavailable()}
        </p>
      )}
    </div>
  );
}

/**
 * Link to the indicator list. The label names the scope the list will
 * actually show, and says so when it is broader than the dashboard view.
 */
export function IndicatorDrilldownLink({
  indicator,
  filters,
  regionName,
}: {
  indicator: IndicatorAnalyticsKey;
  filters: DrilldownFilters;
  regionName?: string;
}) {
  const drilldown = getIndicatorDrilldown(indicator, filters);
  const scope = [
    drilldown.applied.year != null
      ? String(drilldown.applied.year)
      : m.visualization_drill_all_years(),
    drilldown.applied.region != null && regionName
      ? regionName
      : m.visualization_drill_all_regions(),
  ].join(", ");
  const label = m.visualization_drill_open({ scope });

  return (
    <div className="flex min-w-0 flex-col items-start gap-1">
      <Button asChild size="sm" variant="outline">
        {drilldown.to === "/indicators/roadmap-signals" ? (
          <Link to={drilldown.to} search={drilldown.search}>
            {label}
            <ArrowRight data-icon="inline-end" />
          </Link>
        ) : (
          <Link to={drilldown.to} search={drilldown.search}>
            {label}
            <ArrowRight data-icon="inline-end" />
          </Link>
        )}
      </Button>
      {drilldown.dropped.length > 0 ? (
        <p className="text-xs text-muted-foreground">
          {m.visualization_drill_broader()}
        </p>
      ) : null}
    </div>
  );
}

export function YearSelect({
  id,
  years,
  value,
  onChange,
}: {
  id: string;
  years: readonly number[];
  value: number | undefined;
  onChange: (year: number) => void;
}) {
  return (
    <div className="flex items-center gap-2">
      <label htmlFor={id} className="text-sm text-muted-foreground">
        {m.visualization_year_label()}
      </label>
      <Select
        value={value == null ? "" : String(value)}
        onValueChange={(next) => onChange(Number(next))}
      >
        <SelectTrigger id={id} className="w-[110px]">
          <SelectValue />
        </SelectTrigger>
        <SelectContent>
          {years.map((year) => (
            <SelectItem key={year} value={String(year)}>
              {year}
            </SelectItem>
          ))}
        </SelectContent>
      </Select>
    </div>
  );
}

/**
 * One indicator's findings and rate by year as aligned small multiples, with
 * the selected year's numbers and a list link under the chart.
 */
export function IndicatorYearPanels({
  indicator,
  label,
  rows,
  selectedYear,
  onSelectYear,
  region,
}: {
  indicator: IndicatorAnalyticsKey;
  label: string;
  rows: readonly RateRow[];
  selectedYear: number | undefined;
  onSelectYear: (year: number) => void;
  region?: { id: number; name: string };
}) {
  const contract = getRateContract(indicator);
  const rateCopy = getRateCopy(contract);
  const option = useMemo(
    () =>
      buildCountRateYearChart(
        rows,
        contract,
        getRateCopy(contract).chart,
        selectedYear,
      ),
    [rows, contract, selectedYear],
  );
  const selectedRow = rows.find((row) => row.key === selectedYear);
  const hasRate = contract.status === "available";

  return (
    <Card size="sm" className="min-w-0">
      <CardHeader>
        <CardTitle className="text-base">{label}</CardTitle>
        <CardDescription>
          {rateCopy.chart.countAxis}
          {rateCopy.caveat ? (
            <span className="mt-1 flex items-start gap-1">
              <Info className="mt-0.5 size-3 shrink-0" aria-hidden />
              {rateCopy.caveat}
            </span>
          ) : null}
        </CardDescription>
      </CardHeader>
      <CardContent className="space-y-2">
        <EChart
          option={option}
          className="w-full"
          style={{ height: hasRate ? "280px" : "170px" }}
          ariaLabel={label}
          onCategoryClick={({ name }) => {
            const year = Number(name);
            if (Number.isInteger(year)) onSelectYear(year);
          }}
        />
        {hasRate ? (
          <p className="text-xs text-muted-foreground">{rateCopy.definition}</p>
        ) : (
          <RateUnavailablePanel rateCopy={rateCopy} className="min-h-[96px]" />
        )}
      </CardContent>
      <CardFooter className="flex flex-col items-start gap-3">
        {selectedYear != null ? (
          <RateRowSummary
            row={selectedRow}
            label={String(selectedYear)}
            contract={contract}
            rateCopy={rateCopy}
          />
        ) : null}
        <IndicatorDrilldownLink
          indicator={indicator}
          filters={{ year: selectedYear, region: region?.id }}
          regionName={region?.name}
        />
      </CardFooter>
    </Card>
  );
}
