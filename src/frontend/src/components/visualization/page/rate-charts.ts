import type { EChartsOption } from "echarts";
import { formatNumber } from "@/lib/formatters";
import type { FunnelUnit } from "@/lib/funnel";
import { controlLimits, limitCurve, Z_95, Z_998 } from "@/lib/funnel";
import type { RateContract, RateRow } from "@/lib/indicator-rates";

// Fixed chart colors. One hue carries every measure because each panel shows a
// single series; the accent marks only the selected year or region.
const MEASURE_COLOR = "#2a78d6";
const SELECTED_COLOR = "#d95926";
const AXIS_COLOR = "#9ca3af";
const GRID_COLOR = "rgba(156,163,175,0.2)";
const TOOLTIP_BG = "rgba(17,24,39,0.96)";
const TOOLTIP_BORDER = "rgba(255,255,255,0.08)";
const BAR_RADIUS_UP: [number, number, number, number] = [4, 4, 0, 0];
const BAR_RADIUS_RIGHT: [number, number, number, number] = [0, 4, 4, 0];

export type RateChartCopy = {
  countAxis: string;
  baseAxis: string;
  rateAxis: string;
  count: string;
  base: string;
  rate: string;
  noRow: string;
  rateUnavailable: string;
};

type Category = { key: number; label: string };

/**
 * Count and rate by year for one indicator as aligned small multiples: the
 * count panel on top, the rate panel below, one shared category x axis. The
 * rate panel is omitted when the contract has no base; callers render the
 * reason in its place.
 */
export function buildCountRateYearChart(
  rows: readonly RateRow[],
  contract: RateContract,
  copy: RateChartCopy,
  selectedYear: number | undefined,
): EChartsOption {
  const years = rows.map((row) => String(row.key));
  const hasRate = contract.status === "available";
  const grids = hasRate
    ? [
        { left: 56, right: 16, top: 28, height: "34%" },
        { left: 56, right: 16, top: "58%", bottom: 28 },
      ]
    : [{ left: 56, right: 16, top: 28, bottom: 28 }];

  return {
    backgroundColor: "transparent",
    animationDuration: 300,
    textStyle: { color: AXIS_COLOR, fontFamily: "inherit" },
    axisPointer: { link: [{ xAxisIndex: "all" }] },
    tooltip: {
      trigger: "axis",
      axisPointer: { type: "shadow" },
      confine: true,
      backgroundColor: TOOLTIP_BG,
      borderColor: TOOLTIP_BORDER,
      textStyle: { color: "#f8fafc" },
      formatter: (params: unknown) =>
        formatRowTooltip(rows, readAxisIndex(params), years, contract, copy),
    },
    grid: grids,
    xAxis: grids.map((_, index) => ({
      type: "category" as const,
      gridIndex: index,
      data: years,
      axisLine: { lineStyle: { color: AXIS_COLOR } },
      axisTick: { show: false },
      axisLabel: {
        color: AXIS_COLOR,
        fontSize: 11,
        // Only the bottom panel labels the shared axis.
        show: index === grids.length - 1,
      },
    })),
    yAxis: grids.map((_, index) => ({
      type: "value" as const,
      gridIndex: index,
      name: index === 0 ? copy.countAxis : copy.rateAxis,
      nameLocation: "end" as const,
      nameGap: 10,
      nameTextStyle: { color: AXIS_COLOR, fontSize: 11, align: "left" },
      axisLabel: { color: AXIS_COLOR, fontSize: 11, formatter: formatAxis },
      splitLine: { lineStyle: { color: GRID_COLOR } },
      minInterval: index === 0 ? 1 : undefined,
    })),
    series: [
      {
        name: copy.count,
        type: "bar",
        xAxisIndex: 0,
        yAxisIndex: 0,
        barMaxWidth: 24,
        data: rows.map((row) => ({
          value: row.count,
          itemStyle: {
            color: row.key === selectedYear ? SELECTED_COLOR : MEASURE_COLOR,
            borderRadius: BAR_RADIUS_UP,
          },
        })),
      },
      ...(hasRate
        ? [
            {
              name: copy.rate,
              type: "line" as const,
              xAxisIndex: 1,
              yAxisIndex: 1,
              // Years without a valid base stay as gaps, never as zero.
              connectNulls: false,
              symbol: "circle",
              symbolSize: 8,
              lineStyle: { width: 2, color: MEASURE_COLOR },
              itemStyle: { color: MEASURE_COLOR },
              data: rows.map((row) => ({
                value: row.rate,
                itemStyle: {
                  color:
                    row.key === selectedYear ? SELECTED_COLOR : MEASURE_COLOR,
                },
              })),
            },
          ]
        : []),
    ],
  };
}

/**
 * One indicator across regions as aligned horizontal small multiples:
 * findings, base, and rate side by side on one shared region axis. Regions keep
 * the caller's fixed order so the chart does not read as a ranking.
 */
export function buildRegionComparisonChart(
  rows: readonly RateRow[],
  categories: readonly Category[],
  contract: RateContract,
  copy: RateChartCopy,
  selectedRegion: number | undefined,
): EChartsOption {
  const labels = categories.map((category) => category.label);
  const hasRate = contract.status === "available";
  const panels = hasRate
    ? [
        { name: copy.countAxis, pick: (row: RateRow) => row.count },
        { name: copy.baseAxis, pick: (row: RateRow) => row.base },
        { name: copy.rateAxis, pick: (row: RateRow) => row.rate },
      ]
    : [{ name: copy.countAxis, pick: (row: RateRow) => row.count }];
  const labelWidth = 25;
  const panelWidth = (100 - labelWidth - 2) / panels.length;
  const grids = panels.map((_, index) => ({
    left: `${labelWidth + index * panelWidth}%`,
    width: `${panelWidth - 3}%`,
    top: 44,
    bottom: 12,
  }));

  return {
    backgroundColor: "transparent",
    animationDuration: 300,
    textStyle: { color: AXIS_COLOR, fontFamily: "inherit" },
    axisPointer: { link: [{ yAxisIndex: "all" }] },
    tooltip: {
      trigger: "axis",
      axisPointer: { type: "shadow" },
      confine: true,
      backgroundColor: TOOLTIP_BG,
      borderColor: TOOLTIP_BORDER,
      textStyle: { color: "#f8fafc" },
      formatter: (params: unknown) =>
        formatRowTooltip(rows, readAxisIndex(params), labels, contract, copy),
    },
    grid: grids,
    yAxis: grids.map((_, index) => ({
      type: "category" as const,
      gridIndex: index,
      data: labels,
      inverse: true,
      axisLine: { lineStyle: { color: AXIS_COLOR } },
      axisTick: { show: false },
      axisLabel: {
        show: index === 0,
        color: AXIS_COLOR,
        fontSize: 11,
        width: 150,
        overflow: "truncate" as const,
      },
    })),
    xAxis: panels.map((panel, index) => ({
      type: "value" as const,
      gridIndex: index,
      position: "top" as const,
      name: panel.name,
      nameLocation: "middle" as const,
      nameGap: 24,
      nameTextStyle: { color: AXIS_COLOR, fontSize: 11 },
      axisLabel: {
        color: AXIS_COLOR,
        fontSize: 10,
        formatter: formatAxis,
        hideOverlap: true,
      },
      splitLine: { lineStyle: { color: GRID_COLOR } },
      splitNumber: 3,
    })),
    series: panels.map((panel, index) => ({
      name: panel.name,
      type: "bar" as const,
      xAxisIndex: index,
      yAxisIndex: index,
      barMaxWidth: 14,
      data: rows.map((row) => ({
        value: panel.pick(row),
        itemStyle: {
          color: row.key === selectedRegion ? SELECTED_COLOR : MEASURE_COLOR,
          borderRadius: BAR_RADIUS_RIGHT,
        },
      })),
    })),
  };
}

function readAxisIndex(params: unknown) {
  const first = (Array.isArray(params) ? params[0] : params) as
    | { dataIndex?: number }
    | undefined;
  return first?.dataIndex ?? -1;
}

function formatRowTooltip(
  rows: readonly RateRow[],
  index: number,
  labels: readonly string[],
  contract: RateContract,
  copy: RateChartCopy,
) {
  const row = rows[index];
  if (!row) return "";
  const lines = [
    `<strong>${escapeHtml(labels[index] ?? "")}</strong>`,
    `${escapeHtml(copy.count)}: ${row.count == null ? escapeHtml(copy.noRow) : formatNumber(row.count)}`,
  ];
  if (contract.status === "available") {
    lines.push(
      `${escapeHtml(copy.base)}: ${row.base == null ? "—" : formatNumber(row.base)}`,
      `${escapeHtml(copy.rate)}: ${row.rate == null ? escapeHtml(copy.rateUnavailable) : formatRate(row.rate)}`,
    );
  } else {
    lines.push(`${escapeHtml(copy.rate)}: ${escapeHtml(copy.rateUnavailable)}`);
  }
  return lines.join("<br/>");
}

/** Formats a rate per 1,000 with enough precision for small values. */
export function formatRate(value: number) {
  return formatNumber(Number(value.toFixed(value < 10 ? 2 : 1)));
}

function formatAxis(value: number) {
  if (value >= 1_000_000) return `${(value / 1_000_000).toFixed(1)}M`;
  if (value >= 1_000) return `${(value / 1_000).toFixed(0)}K`;
  return String(Number(value.toFixed(2)));
}

function escapeHtml(value: string) {
  return value
    .replaceAll("&", "&amp;")
    .replaceAll("<", "&lt;")
    .replaceAll(">", "&gt;")
    .replaceAll('"', "&quot;");
}

export type FunnelChartUnit = FunnelUnit & { label: string };

/**
 * Funnel plot of region rates: base on a log x axis, rate per 1,000 on y,
 * the pooled rate as a line, and the 95% and 99.8% limits (widened by tau²)
 * as dashed curves. Points outside the 95% limits carry their region name,
 * so the reading does not depend on the point color.
 */
export function buildRegionFunnelChart(
  units: readonly FunnelChartUnit[],
  p0: number,
  tau2: number,
  copy: RateChartCopy,
): EChartsOption {
  const bases = units.map((unit) => unit.n);
  const nMin = Math.max(1, Math.min(...bases) * 0.7);
  const nMax = Math.max(...bases) * 1.4;
  const rates = units.map((unit) => unit.rate * 1000);
  const upperAtMin = controlLimits(p0, nMin, Z_998, tau2).upper * 1000;
  // Round the top up to a whole step so the axis ends on a readable value.
  const rawMax = Math.max(...rates, upperAtMin) * 1.1;
  const step = rawMax > 50 ? 10 : rawMax > 10 ? 5 : 1;
  const yMax = Math.ceil(rawMax / step) * step;
  const curve = (z: number, side: "upper" | "lower", width: number) => ({
    type: "line" as const,
    data: limitCurve(p0, z, side, nMin, nMax, yMax, 120, tau2),
    showSymbol: false,
    silent: true,
    lineStyle: {
      color: AXIS_COLOR,
      width,
      type: "dashed" as const,
      opacity: z === Z_998 ? 0.9 : 0.6,
    },
    tooltip: { show: false },
  });

  return {
    backgroundColor: "transparent",
    animationDuration: 300,
    textStyle: { color: AXIS_COLOR, fontFamily: "inherit" },
    grid: { left: 56, right: 24, top: 24, bottom: 48 },
    tooltip: {
      trigger: "item",
      confine: true,
      backgroundColor: TOOLTIP_BG,
      borderColor: TOOLTIP_BORDER,
      textStyle: { color: "#f8fafc" },
      formatter: (params: unknown) => {
        const index = (params as { dataIndex?: number }).dataIndex ?? -1;
        const unit = units[index];
        if (!unit) return "";
        return [
          `<strong>${escapeHtml(unit.label)}</strong>`,
          `${escapeHtml(copy.rate)}: ${formatRate(unit.rate * 1000)}`,
          `${escapeHtml(copy.count)}: ${formatNumber(unit.k)}`,
          `${escapeHtml(copy.base)}: ${formatNumber(unit.n)}`,
        ].join("<br/>");
      },
    },
    xAxis: {
      type: "log",
      min: nMin,
      max: nMax,
      name: copy.baseAxis,
      nameLocation: "middle",
      nameGap: 30,
      nameTextStyle: { color: AXIS_COLOR, fontSize: 11 },
      axisLabel: {
        color: AXIS_COLOR,
        fontSize: 10,
        formatter: formatAxis,
        showMinLabel: false,
        showMaxLabel: false,
      },
      axisLine: { lineStyle: { color: AXIS_COLOR } },
      splitLine: { lineStyle: { color: GRID_COLOR } },
    },
    yAxis: {
      type: "value",
      min: 0,
      max: yMax,
      name: copy.rateAxis,
      nameTextStyle: { color: AXIS_COLOR, fontSize: 11, align: "left" },
      axisLabel: { color: AXIS_COLOR, fontSize: 10, formatter: formatAxis },
      splitLine: { lineStyle: { color: GRID_COLOR } },
    },
    series: [
      {
        type: "scatter",
        data: units.map((unit) => [unit.n, unit.rate * 1000]),
        symbolSize: 9,
        itemStyle: {
          color: MEASURE_COLOR,
          borderColor: "rgba(0,0,0,0.35)",
          borderWidth: 1,
        },
        label: {
          show: true,
          position: "right",
          color: AXIS_COLOR,
          fontSize: 11,
          formatter: (params: unknown) => {
            const unit = units[(params as { dataIndex: number }).dataIndex];
            return unit && unit.status !== "within" ? unit.label : "";
          },
        },
        z: 3,
      },
      {
        type: "line",
        data: [
          [nMin, p0 * 1000],
          [nMax, p0 * 1000],
        ],
        showSymbol: false,
        silent: true,
        lineStyle: { color: AXIS_COLOR, width: 1 },
        tooltip: { show: false },
      },
      curve(Z_95, "upper", 1),
      curve(Z_95, "lower", 1),
      curve(Z_998, "upper", 1.5),
      curve(Z_998, "lower", 1.5),
    ],
  };
}
