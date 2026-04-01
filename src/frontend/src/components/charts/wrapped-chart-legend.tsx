import type * as echarts from "echarts";

export type WrappedLegendItem = {
  name: string;
  color: string;
};

export function WrappedChartLegend({
  items,
  hiddenNames,
  onToggle,
}: {
  items: WrappedLegendItem[];
  hiddenNames?: Set<string>;
  onToggle?: (name: string) => void;
}) {
  return (
    <div className="flex flex-wrap gap-2 pt-2">
      {items.map((item) => (
        <button
          key={item.name}
          type="button"
          onClick={() => onToggle?.(item.name)}
          aria-pressed={!hiddenNames?.has(item.name)}
          className="inline-flex items-center gap-2 rounded-full border bg-background/70 px-3 py-1 text-xs text-muted-foreground transition-opacity hover:opacity-100"
          style={{ opacity: hiddenNames?.has(item.name) ? 0.45 : 1 }}
        >
          <span
            className="size-2.5 rounded-full"
            style={{ backgroundColor: item.color }}
          />
          <span>{item.name}</span>
        </button>
      ))}
    </div>
  );
}

export function hideChartLegend(
  option: echarts.EChartsOption,
  hide: boolean,
): echarts.EChartsOption {
  if (!hide || !option.legend) {
    return option;
  }

  return {
    ...option,
    legend: Array.isArray(option.legend)
      ? option.legend.map((legend) => ({ ...legend, show: false }))
      : { ...option.legend, show: false },
  };
}

export function applyLegendSelection(
  option: echarts.EChartsOption,
  hiddenNames: Set<string>,
): echarts.EChartsOption {
  if (!option.legend) {
    return option;
  }

  const selected = Object.fromEntries(
    Array.from(hiddenNames).map((name) => [name, false]),
  );

  return {
    ...option,
    legend: Array.isArray(option.legend)
      ? option.legend.map((legend) => ({
          ...legend,
          show: false,
          selected: { ...legend.selected, ...selected },
        }))
      : {
          ...option.legend,
          show: false,
          selected: { ...option.legend.selected, ...selected },
        },
  };
}

export function getLegendItems(
  option: echarts.EChartsOption,
  getFallbackColor: (index: number) => string,
): WrappedLegendItem[] {
  const seriesList = Array.isArray(option.series)
    ? option.series
    : option.series
      ? [option.series]
      : [];
  const legend = Array.isArray(option.legend) ? option.legend[0] : option.legend;
  const legendData = Array.isArray(legend?.data)
    ? legend.data.map((item) =>
        typeof item === "string" ? item : (item?.name ?? ""),
      )
    : [];

  if (!legendData.length) {
    return [];
  }

  return legendData
    .filter(Boolean)
    .map((name, index) => {
      const legendEntry = Array.isArray(legend?.data) ? legend.data[index] : null;
      const matchedSeries = seriesList.find(
        (series) => typeof series?.name === "string" && series.name === name,
      ) as {
        itemStyle?: { color?: unknown };
        lineStyle?: { color?: unknown };
        data?: Array<{ name?: string; itemStyle?: { color?: unknown } }>;
      } | null;

      const seriesDatum = matchedSeries?.data?.find((item) => item?.name === name);
      const legendColor =
        typeof legendEntry === "object" &&
        legendEntry &&
        "itemStyle" in legendEntry &&
        typeof legendEntry.itemStyle === "object" &&
        legendEntry.itemStyle &&
        "color" in legendEntry.itemStyle &&
        typeof legendEntry.itemStyle.color === "string"
          ? legendEntry.itemStyle.color
          : null;

      const color =
        legendColor ||
        (typeof seriesDatum?.itemStyle?.color === "string" &&
          seriesDatum.itemStyle.color) ||
        (typeof matchedSeries?.itemStyle?.color === "string" &&
          matchedSeries.itemStyle.color) ||
        (typeof matchedSeries?.lineStyle?.color === "string" &&
          matchedSeries.lineStyle.color) ||
        getFallbackColor(index);

      return { name, color };
    });
}
