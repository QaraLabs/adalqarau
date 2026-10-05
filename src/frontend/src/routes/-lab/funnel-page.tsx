import type { EChartsOption } from "echarts";
import { useState } from "react";
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@/components/ui/card";
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table";
import { formatNumber } from "@/lib/formatters";
import { useLocale } from "@/lib/locale-context";
import { cn } from "@/lib/utils";
import { m } from "@/paraglide/messages.js";
import type { FunnelStatus, RankedUnit } from "./funnel-math";
import type { LabChartColors } from "./lab-chart";
import { FUNNEL_PARAMETERS, FUNNEL_UNITS } from "./funnel-fixture";
import { limitCurve, pooledRate, rankUnits, Z_95, Z_998 } from "./funnel-math";
import { LabChart, labChartColors, useIsDark } from "./lab-chart";
import {
  BackendRequirements,
  formatFixed,
  LabFooter,
  LabIntro,
  LabMethodPage,
  ReadingRules,
} from "./lab-page";

const X_MIN = 500;
const X_MAX = 600_000;
const Y_MAX = 30;
const RANKED = rankUnits(FUNNEL_UNITS, FUNNEL_PARAMETERS);
const P0 = pooledRate(FUNNEL_UNITS);
const TABLE_ORDER = [...RANKED].sort((a, b) => a.rankByShrunk - b.rankByShrunk);
// The paper's constructed small-denominator example; selected on first load.
const DEFAULT_UNIT = "U02";

const perThousand = (proportion: number) => proportion * 1000;

function statusColor(status: FunnelStatus, colors: LabChartColors) {
  return status === "above998" ? colors.orange : colors.blue;
}

function statusLabel(status: FunnelStatus) {
  switch (status) {
    case "above998":
      return m.lab_funnel_status_above998();
    case "above95":
      return m.lab_funnel_status_above95();
    case "below95":
      return m.lab_funnel_status_below95();
    case "within":
      return m.lab_funnel_status_within();
  }
}

function unitTooltip(name: string) {
  const unit = RANKED.find((item) => item.id === name);
  if (!unit) return "";
  return m.lab_funnel_tooltip({
    unit: unit.id,
    flags: formatNumber(unit.k),
    contracts: formatNumber(unit.n),
    raw: formatFixed(perThousand(unit.raw), 1),
    shrunk: formatFixed(perThousand(unit.shrunk), 1),
  });
}

function tooltipStyle(colors: LabChartColors) {
  return {
    backgroundColor: colors.surface,
    borderColor: colors.faint,
    textStyle: { color: colors.ink, fontSize: 12 },
  };
}

function buildFunnelOption(
  colors: LabChartColors,
  activeId: string | null,
): EChartsOption {
  const limitLine = (z: number, side: "upper" | "lower") => ({
    type: "line" as const,
    data: limitCurve(P0, z, side, X_MIN, X_MAX, Y_MAX),
    showSymbol: false,
    silent: true,
    tooltip: { show: false },
    lineStyle: {
      color: colors.ink2,
      width: 1.2,
      type: z === Z_95 ? ("dashed" as const) : ("solid" as const),
    },
  });
  return {
    animation: false,
    textStyle: { fontFamily: "inherit" },
    grid: { left: 56, right: 24, top: 16, bottom: 52 },
    tooltip: {
      trigger: "item",
      ...tooltipStyle(colors),
      formatter: (params) =>
        unitTooltip(Array.isArray(params) ? "" : String(params.name)),
    },
    xAxis: {
      type: "log",
      min: X_MIN,
      max: X_MAX,
      name: m.lab_funnel_axis_x(),
      nameLocation: "middle",
      nameGap: 32,
      nameTextStyle: { color: colors.ink, fontSize: 12 },
      axisLine: { lineStyle: { color: colors.muted } },
      axisLabel: {
        color: colors.ink2,
        fontSize: 11,
        formatter: (value: number) => formatNumber(value),
      },
      splitLine: { show: false },
    },
    yAxis: {
      type: "value",
      min: 0,
      max: Y_MAX,
      interval: 5,
      name: m.lab_funnel_axis_y(),
      nameLocation: "middle",
      nameGap: 36,
      nameTextStyle: { color: colors.ink, fontSize: 12 },
      axisLabel: { color: colors.ink2, fontSize: 11 },
      splitLine: { lineStyle: { color: colors.faint } },
    },
    series: [
      limitLine(Z_95, "upper"),
      limitLine(Z_95, "lower"),
      limitLine(Z_998, "upper"),
      limitLine(Z_998, "lower"),
      {
        type: "line",
        data: [
          [X_MIN, perThousand(P0)],
          [X_MAX, perThousand(P0)],
        ],
        showSymbol: false,
        silent: true,
        tooltip: { show: false },
        lineStyle: { color: colors.ink, width: 2 },
      },
      {
        type: "scatter",
        z: 5,
        data: RANKED.map((unit) => {
          const active = unit.id === activeId;
          const dimmed = activeId !== null && !active;
          return {
            name: unit.id,
            value: [unit.n, Math.min(perThousand(unit.raw), Y_MAX)],
            symbolSize: active ? 16 : 11,
            itemStyle: {
              color: statusColor(unit.status, colors),
              borderColor: active ? colors.ink : colors.surface,
              borderWidth: 2,
              opacity: dimmed ? 0.35 : 1,
            },
            label: {
              show:
                active ||
                unit.n < 1_000 ||
                (unit.status === "above998" && perThousand(unit.raw) > 15),
              position: "right",
              formatter: unit.id,
              color: colors.ink,
              fontSize: 11,
            },
          };
        }),
      },
    ],
  };
}

function buildRankOption(
  colors: LabChartColors,
  activeId: string | null,
): EChartsOption {
  const columns = [
    m.lab_funnel_rank_count(),
    m.lab_funnel_rank_raw(),
    m.lab_funnel_rank_shrunk(),
  ];
  const ordered = [...RANKED].sort(
    (a, b) => Number(a.id === activeId) - Number(b.id === activeId),
  );
  return {
    animation: false,
    textStyle: { fontFamily: "inherit" },
    grid: { left: 88, right: 56, top: 52, bottom: 12 },
    tooltip: {
      trigger: "item",
      ...tooltipStyle(colors),
      formatter: (params) => {
        if (Array.isArray(params)) return "";
        const unit = RANKED.find((item) => item.id === params.name);
        if (!unit) return "";
        return m.lab_funnel_rank_tooltip({
          unit: unit.id,
          count: unit.rankByCount,
          raw: unit.rankByRaw,
          shrunk: unit.rankByShrunk,
        });
      },
    },
    xAxis: {
      type: "category",
      data: columns,
      position: "top",
      boundaryGap: false,
      axisLine: { show: false },
      axisTick: { show: false },
      axisLabel: { color: colors.ink, fontSize: 12 },
    },
    // Rank ticks are omitted: the active unit carries its ranks as labels, and
    // the table lists every rank. Axis ticks collided with those labels.
    yAxis: {
      type: "value",
      inverse: true,
      min: 1,
      max: RANKED.length,
      axisLabel: { show: false },
      splitLine: { show: false },
    },
    series: ordered.map((unit) => {
      const active = unit.id === activeId;
      const color = statusColor(unit.status, colors);
      const ranks = [unit.rankByCount, unit.rankByRaw, unit.rankByShrunk];
      return {
        type: "line" as const,
        name: unit.id,
        triggerEvent: true,
        z: active ? 10 : 2,
        symbolSize: active ? 9 : 5,
        lineStyle: {
          color,
          width: active ? 3 : 1.2,
          opacity: active ? 1 : 0.35,
        },
        itemStyle: {
          color,
          opacity: active ? 1 : 0.5,
          borderColor: colors.surface,
          borderWidth: 1.5,
        },
        data: ranks.map((rank, index) => ({
          name: unit.id,
          value: rank,
          label: {
            show: active,
            position:
              index === 0
                ? ("left" as const)
                : index === 1
                  ? ("top" as const)
                  : ("right" as const),
            formatter: index === 0 ? `${unit.id} #${rank}` : `#${rank}`,
            color: colors.ink,
            fontSize: 11,
          },
        })),
      };
    }),
  };
}

export function FunnelPage() {
  // Subscribes to locale changes; chart options embed localized labels.
  useLocale();
  const dark = useIsDark();
  const [selectedId, setSelectedId] = useState<string>(DEFAULT_UNIT);
  const [hoveredId, setHoveredId] = useState<string | null>(null);
  const activeId = hoveredId ?? selectedId;
  const colors = labChartColors(dark);

  const funnelOption = buildFunnelOption(colors, activeId);
  const rankOption = buildRankOption(colors, activeId);
  const active = RANKED.find((unit) => unit.id === activeId);

  return (
    <LabMethodPage code="M2">
      <LabIntro>{m.lab_funnel_intro()}</LabIntro>

      <p className="text-sm text-muted-foreground">
        {m.lab_funnel_parameters({
          pooled: formatFixed(perThousand(P0), 2),
          alpha: formatFixed(FUNNEL_PARAMETERS.alpha, 2),
          beta: formatFixed(FUNNEL_PARAMETERS.beta, 1),
        })}
      </p>

      <div className="grid min-w-0 gap-4 xl:grid-cols-[3fr_2fr]">
        <Card className="min-w-0">
          <CardHeader>
            <CardTitle>{m.lab_funnel_chart_title()}</CardTitle>
            <FunnelLegend colors={colors} />
          </CardHeader>
          <CardContent>
            <LabChart
              option={funnelOption}
              height={340}
              label={m.lab_funnel_chart_label({ count: RANKED.length })}
              onItemHover={setHoveredId}
              onItemClick={setSelectedId}
            />
          </CardContent>
        </Card>
        <Card className="min-w-0">
          <CardHeader>
            <CardTitle>{m.lab_funnel_rank_title()}</CardTitle>
            <CardDescription>{m.lab_funnel_rank_description()}</CardDescription>
          </CardHeader>
          <CardContent>
            <LabChart
              option={rankOption}
              height={340}
              label={m.lab_funnel_rank_label()}
              onItemHover={setHoveredId}
              onItemClick={setSelectedId}
            />
          </CardContent>
        </Card>
      </div>

      {active ? <ActiveUnitSummary unit={active} /> : null}

      <Card className="min-w-0">
        <CardHeader>
          <CardTitle>{m.lab_funnel_table_title()}</CardTitle>
          <CardDescription>{m.lab_funnel_table_hint()}</CardDescription>
        </CardHeader>
        <CardContent className="overflow-x-auto">
          <UnitTable
            activeId={activeId}
            selectedId={selectedId}
            colors={colors}
            onHover={setHoveredId}
            onSelect={setSelectedId}
          />
        </CardContent>
      </Card>

      <LabFooter>
        <ReadingRules
          items={[
            m.lab_funnel_rule_1(),
            m.lab_funnel_rule_2(),
            m.lab_funnel_rule_3(),
            m.lab_funnel_rule_4(),
          ]}
        />
        <BackendRequirements
          items={[
            {
              field:
                "unit_id, eligible_contract_count (n), flagged_contract_count (k)",
              note: m.lab_funnel_backend_counts(),
            },
            {
              field:
                "rate_contract { counting_unit, population, time_basis, filters }",
              note: m.lab_funnel_backend_contract(),
            },
            {
              field:
                "prior { alpha, beta, estimator, unit_population, fitted_at }",
              note: m.lab_funnel_backend_prior(),
            },
            {
              field: "overdispersion { phi, method }",
              note: m.lab_funnel_backend_dispersion(),
            },
            {
              field: "snapshot_id, calculated_at",
              note: m.lab_funnel_backend_snapshot(),
            },
          ]}
        />
      </LabFooter>
    </LabMethodPage>
  );
}

function FunnelLegend({ colors }: { colors: LabChartColors }) {
  const lineSwatch = (
    dash: string | undefined,
    width: number,
    color: string,
  ) => (
    <svg aria-hidden width="24" height="8" className="shrink-0">
      <line
        x1="0"
        x2="24"
        y1="4"
        y2="4"
        stroke={color}
        strokeWidth={width}
        strokeDasharray={dash}
      />
    </svg>
  );
  const dot = (color: string) => (
    <span
      aria-hidden
      className="size-2.5 shrink-0 rounded-full"
      style={{ backgroundColor: color }}
    />
  );
  const items = [
    { swatch: dot(colors.orange), label: m.lab_funnel_legend_above() },
    { swatch: dot(colors.blue), label: m.lab_funnel_legend_other() },
    {
      swatch: lineSwatch(undefined, 2, colors.ink),
      label: m.lab_funnel_legend_pooled(),
    },
    {
      swatch: lineSwatch("5 4", 1.2, colors.ink2),
      label: m.lab_funnel_legend_95(),
    },
    {
      swatch: lineSwatch(undefined, 1.2, colors.ink2),
      label: m.lab_funnel_legend_998(),
    },
  ];
  return (
    <ul className="flex flex-wrap gap-x-4 gap-y-1 text-xs text-muted-foreground">
      {items.map((item) => (
        <li key={item.label} className="flex items-center gap-1.5">
          {item.swatch}
          {item.label}
        </li>
      ))}
    </ul>
  );
}

function ActiveUnitSummary({ unit }: { unit: RankedUnit }) {
  return (
    <div
      aria-live="polite"
      className="rounded-2xl border bg-muted/40 px-4 py-3 text-sm leading-6"
    >
      <p>
        {m.lab_funnel_detail({
          unit: unit.id,
          flags: formatNumber(unit.k),
          contracts: formatNumber(unit.n),
          raw: formatFixed(perThousand(unit.raw), 1),
          shrunk: formatFixed(perThousand(unit.shrunk), 1),
          adjustment: formatFixed(perThousand(unit.shrunk - unit.raw), 1),
          status: statusLabel(unit.status),
        })}
      </p>
      <p className="text-muted-foreground">
        {m.lab_funnel_detail_ranks({
          count: unit.rankByCount,
          raw: unit.rankByRaw,
          shrunk: unit.rankByShrunk,
        })}
      </p>
    </div>
  );
}

function UnitTable({
  activeId,
  selectedId,
  colors,
  onHover,
  onSelect,
}: {
  activeId: string | null;
  selectedId: string;
  colors: LabChartColors;
  onHover: (id: string | null) => void;
  onSelect: (id: string) => void;
}) {
  return (
    <Table className="min-w-[760px]">
      <TableHeader>
        <TableRow>
          <TableHead>{m.lab_funnel_col_unit()}</TableHead>
          <TableHead className="text-right">
            {m.lab_funnel_col_contracts()}
          </TableHead>
          <TableHead className="text-right">
            {m.lab_funnel_col_flags()}
          </TableHead>
          <TableHead className="text-right">{m.lab_funnel_col_raw()}</TableHead>
          <TableHead className="text-right">
            {m.lab_funnel_col_shrunk()}
          </TableHead>
          <TableHead className="text-right">
            {m.lab_funnel_col_adjustment()}
          </TableHead>
          <TableHead className="text-right">
            {m.lab_funnel_col_ranks()}
          </TableHead>
          <TableHead>{m.lab_funnel_col_status()}</TableHead>
        </TableRow>
      </TableHeader>
      <TableBody>
        {TABLE_ORDER.map((unit) => (
          <TableRow
            key={unit.id}
            data-state={unit.id === activeId ? "selected" : undefined}
            onMouseEnter={() => onHover(unit.id)}
            onMouseLeave={() => onHover(null)}
          >
            <TableCell>
              <button
                type="button"
                aria-pressed={unit.id === selectedId}
                onClick={() => onSelect(unit.id)}
                onFocus={() => onHover(unit.id)}
                onBlur={() => onHover(null)}
                className={cn(
                  "flex items-center gap-2 rounded-md px-1 font-mono text-sm focus-visible:ring-[3px] focus-visible:ring-ring/50 focus-visible:outline-none",
                  unit.id === selectedId && "font-semibold underline",
                )}
              >
                <span
                  aria-hidden
                  className="size-2.5 rounded-full"
                  style={{ backgroundColor: statusColor(unit.status, colors) }}
                />
                {unit.id}
              </button>
            </TableCell>
            <TableCell className="text-right tabular-nums">
              {formatNumber(unit.n)}
            </TableCell>
            <TableCell className="text-right tabular-nums">
              {formatNumber(unit.k)}
            </TableCell>
            <TableCell className="text-right tabular-nums">
              {formatFixed(perThousand(unit.raw), 1)}
            </TableCell>
            <TableCell className="text-right font-medium tabular-nums">
              {formatFixed(perThousand(unit.shrunk), 1)}
            </TableCell>
            <TableCell className="text-right tabular-nums">
              {formatFixed(perThousand(unit.shrunk - unit.raw), 1)}
            </TableCell>
            <TableCell className="text-right tabular-nums">
              #{unit.rankByCount} / #{unit.rankByRaw} / #{unit.rankByShrunk}
            </TableCell>
            <TableCell>{statusLabel(unit.status)}</TableCell>
          </TableRow>
        ))}
      </TableBody>
    </Table>
  );
}
