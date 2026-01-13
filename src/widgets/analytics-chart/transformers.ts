import type { ComposeOption } from "echarts/core";
import type {
  LineSeriesOption,
  BarSeriesOption,
  PieSeriesOption,
} from "echarts/charts";
import type {
  TooltipComponentOption,
  LegendComponentOption,
  GridComponentOption,
} from "echarts/components";
import type { components } from "@/shared/api/schema";

type EChartsOption = ComposeOption<
  | TooltipComponentOption
  | LegendComponentOption
  | GridComponentOption
  | LineSeriesOption
  | BarSeriesOption
  | PieSeriesOption
>;

// Color palette for indicators
const INDICATOR_COLORS: Record<string, string> = {
  CONTRACT_DIFF: "#3b82f6", // blue
  DUMPING_CONTRACT: "#ef4444", // red
  MINIMAL_DUMPING_CONTRACT: "#f97316", // orange
  PROBLEMATIC_CONTRACT: "#eab308", // yellow
  CUSTOMER_SUPPLIER_PAIR: "#22c55e", // green
  FREQUENT_COBIDDERS: "#8b5cf6", // purple
  ANOMALOUS_PRICES: "#ec4899", // pink
};

// Format large numbers
const formatNumber = (value: number): string => {
  if (value >= 1000000) return (value / 1000000).toFixed(1) + "M";
  if (value >= 1000) return (value / 1000).toFixed(0) + "K";
  return value.toString();
};

// Base tooltip config
const baseTooltip: TooltipComponentOption = {
  trigger: "axis",
  axisPointer: { type: "cross" },
};

// Base grid config
const baseGrid: GridComponentOption = {
  left: "3%",
  right: "4%",
  bottom: "15%",
  top: "3%",
  containLabel: true,
};

/**
 * Transform indicators by year data to line chart
 */
export function transformIndicatorsByYear(
  data: components["schemas"]["home.v1.GetIndicatorsByYearResponse"],
): EChartsOption {
  if (!data.indicators) return {};

  const allYears = new Set<number>();
  data.indicators.forEach((indicator) => {
    indicator.years?.forEach((y) => {
      if (y.year) allYears.add(y.year);
    });
  });
  const years = Array.from(allYears).sort((a, b) => a - b);

  const series: LineSeriesOption[] = data.indicators.map((indicator) => {
    const yearMap = new Map<number, number>();
    indicator.years?.forEach((y) => {
      if (y.year && y.count !== undefined) {
        yearMap.set(y.year, Number(y.count));
      }
    });

    return {
      name: indicator.label || indicator.indicator,
      type: "line",
      smooth: true,
      data: years.map((year) => yearMap.get(year) || 0),
      itemStyle: {
        color: INDICATOR_COLORS[indicator.indicator || ""] || "#64748b",
      },
      lineStyle: { width: 2 },
    };
  });

  return {
    tooltip: baseTooltip,
    legend: {
      type: "scroll",
      bottom: 0,
      data: data.indicators.map((i) => i.label || i.indicator || ""),
    },
    grid: baseGrid,
    xAxis: {
      type: "category",
      boundaryGap: false,
      data: years.map(String),
    },
    yAxis: {
      type: "value",
      axisLabel: { formatter: formatNumber },
    },
    series,
  };
}

/**
 * Transform indicators by region data to stacked bar chart
 */
export function transformIndicatorsByRegion(
  data: components["schemas"]["home.v1.GetIndicatorsByRegionResponse"],
): EChartsOption {
  if (!data.regions) return {};

  const sortedRegions = [...data.regions].sort((a, b) => {
    const totalA =
      a.indicators?.reduce((sum, ind) => sum + Number(ind.count || 0), 0) || 0;
    const totalB =
      b.indicators?.reduce((sum, ind) => sum + Number(ind.count || 0), 0) || 0;
    return totalB - totalA;
  });

  const regionNames = sortedRegions.map(
    (r) => r.regionName || `Region ${r.regionId}`,
  );
  const indicatorNames =
    sortedRegions[0]?.indicators?.map((i) => i.label || i.indicator || "") ||
    [];

  const series: BarSeriesOption[] = (sortedRegions[0]?.indicators || []).map(
    (ind, index) => ({
      name: ind.label || ind.indicator,
      type: "bar",
      stack: "total",
      emphasis: { focus: "series" },
      data: sortedRegions.map((region) =>
        Number(region.indicators?.[index]?.count || 0),
      ),
      itemStyle: { color: INDICATOR_COLORS[ind.indicator || ""] || "#64748b" },
    }),
  );

  return {
    tooltip: { trigger: "axis", axisPointer: { type: "shadow" } },
    legend: { type: "scroll", bottom: 0, data: indicatorNames },
    grid: baseGrid,
    xAxis: {
      type: "category",
      data: regionNames,
      axisLabel: { rotate: 45, fontSize: 10 },
    },
    yAxis: {
      type: "value",
      axisLabel: { formatter: formatNumber },
    },
    series,
  };
}

/**
 * Transform market stats data to dual-axis line chart
 */
export function transformMarketStats(
  data: components["schemas"]["home.v1.GetMarketStatsByYearResponse"],
): EChartsOption {
  if (!data.years) return {};

  const years = data.years.map((y) => String(y.year));
  const contracts = data.years.map((y) => Number(y.contractCount || 0));
  const suppliers = data.years.map((y) => Number(y.uniqueSuppliers || 0));
  const customers = data.years.map((y) => Number(y.uniqueCustomers || 0));

  return {
    tooltip: {
      trigger: "axis",
      axisPointer: { type: "cross" },
    },
    legend: {
      bottom: 0,
      data: ["Контракты", "Поставщики", "Заказчики"],
    },
    grid: baseGrid,
    xAxis: {
      type: "category",
      data: years,
    },
    yAxis: [
      {
        type: "value",
        name: "Контракты",
        position: "left",
        axisLabel: { formatter: formatNumber },
      },
      {
        type: "value",
        name: "Участники",
        position: "right",
        axisLabel: { formatter: formatNumber },
      },
    ],
    series: [
      {
        name: "Контракты",
        type: "line",
        smooth: true,
        data: contracts,
        itemStyle: { color: "#3b82f6" },
      },
      {
        name: "Поставщики",
        type: "line",
        smooth: true,
        yAxisIndex: 1,
        data: suppliers,
        itemStyle: { color: "#22c55e" },
      },
      {
        name: "Заказчики",
        type: "line",
        smooth: true,
        yAxisIndex: 1,
        data: customers,
        itemStyle: { color: "#f97316" },
      },
    ],
  };
}

/**
 * Transform tender competition data to line chart
 */
export function transformTenderCompetition(
  data: components["schemas"]["home.v1.GetTenderCompetitionByYearResponse"],
): EChartsOption {
  if (!data.years) return {};

  const years = data.years.map((y) => String(y.year));
  const avgParticipants = data.years.map((y) =>
    Number(y.avgParticipants?.toFixed(2) || 0),
  );

  return {
    tooltip: {
      trigger: "axis",
      formatter: (params: unknown) => {
        const p = params as { name: string; value: number }[];
        if (!p?.[0]) return "";
        return `${p[0].name}<br/>Средн. участников: <b>${p[0].value.toFixed(2)}</b>`;
      },
    },
    grid: baseGrid,
    xAxis: {
      type: "category",
      data: years,
    },
    yAxis: {
      type: "value",
      name: "Средн. участников",
      min: 0,
    },
    series: [
      {
        type: "line",
        smooth: true,
        data: avgParticipants,
        itemStyle: { color: "#8b5cf6" },
        areaStyle: { color: "rgba(139, 92, 246, 0.1)" },
      },
    ],
  };
}

/**
 * Transform participant distribution data to horizontal bar chart
 */
export function transformParticipantDistribution(
  data: components["schemas"]["home.v1.GetTenderParticipantDistributionResponse"],
): EChartsOption {
  if (!data.buckets) return {};

  const labels = data.buckets.map((b) => b.label || String(b.participantCount));
  const counts = data.buckets.map((b) => Number(b.tenderCount || 0));

  // Calculate percentages
  const total = counts.reduce((a, b) => a + b, 0);
  const percentages = counts.map((c) => ((c / total) * 100).toFixed(1));

  return {
    tooltip: {
      trigger: "axis",
      axisPointer: { type: "shadow" },
      formatter: (params: unknown) => {
        const p = params as {
          name: string;
          value: number;
          dataIndex: number;
        }[];
        if (!p?.[0]) return "";
        return `${p[0].name} участников<br/>Тендеров: <b>${formatNumber(p[0].value)}</b> (${percentages[p[0].dataIndex]}%)`;
      },
    },
    grid: { ...baseGrid, left: "10%" },
    xAxis: {
      type: "value",
      axisLabel: { formatter: formatNumber },
    },
    yAxis: {
      type: "category",
      data: labels,
      axisLabel: { formatter: (v: string) => `${v} уч.` },
    },
    series: [
      {
        type: "bar",
        data: counts,
        itemStyle: {
          color: (params: { dataIndex: number }) => {
            // Highlight single-bid tenders (1 participant)
            return params.dataIndex === 0 ? "#ef4444" : "#3b82f6";
          },
        },
        label: {
          show: true,
          position: "right",
          formatter: (params: { dataIndex: number }) =>
            `${percentages[params.dataIndex]}%`,
        },
      },
    ],
  };
}

/**
 * Transform high-risk cobidders data to bar chart
 */
export function transformHighRiskCobidders(
  data: components["schemas"]["home.v1.GetHighRiskCobiddersByYearResponse"],
): EChartsOption {
  if (!data.years) return {};

  const years = data.years.map((y) => String(y.year));
  const pairCounts = data.years.map((y) => Number(y.pairCount || 0));

  return {
    tooltip: {
      trigger: "axis",
      axisPointer: { type: "shadow" },
      formatter: (params: unknown) => {
        const p = params as { name: string; value: number }[];
        if (!p?.[0]) return "";
        return `${p[0].name}<br/>Высокорисковых пар: <b>${formatNumber(p[0].value)}</b><br/>Порог: ${data.threshold || 70}%`;
      },
    },
    grid: baseGrid,
    xAxis: {
      type: "category",
      data: years,
    },
    yAxis: {
      type: "value",
      name: "Кол-во пар",
      axisLabel: { formatter: formatNumber },
    },
    series: [
      {
        type: "bar",
        data: pairCounts,
        itemStyle: { color: "#ef4444" },
      },
    ],
  };
}

/**
 * Transform partnership by trade method data to stacked area chart
 */
export function transformPartnershipByTrade(
  data: components["schemas"]["home.v1.GetPartnershipByTradeMethodResponse"],
): EChartsOption {
  if (!data.tradeMethods) return {};

  // Collect all years
  const allYears = new Set<number>();
  data.tradeMethods.forEach((tm) => {
    tm.years?.forEach((y) => {
      if (y.year) allYears.add(y.year);
    });
  });
  const years = Array.from(allYears).sort((a, b) => a - b);

  const colors = [
    "#3b82f6",
    "#22c55e",
    "#f97316",
    "#8b5cf6",
    "#ef4444",
    "#eab308",
  ];

  const series: LineSeriesOption[] = data.tradeMethods.map((tm, index) => {
    const yearMap = new Map<number, number>();
    tm.years?.forEach((y) => {
      if (y.year) yearMap.set(y.year, Number(y.count || 0));
    });

    return {
      name: tm.tradeMethod || `Метод ${index + 1}`,
      type: "line",
      stack: "total",
      smooth: true,
      areaStyle: {},
      emphasis: { focus: "series" },
      data: years.map((year) => yearMap.get(year) || 0),
      itemStyle: { color: colors[index % colors.length] },
    };
  });

  return {
    tooltip: {
      trigger: "axis",
      axisPointer: { type: "cross" },
    },
    legend: {
      type: "scroll",
      bottom: 0,
      data: data.tradeMethods.map((tm) => tm.tradeMethod || ""),
    },
    grid: baseGrid,
    xAxis: {
      type: "category",
      boundaryGap: false,
      data: years.map(String),
    },
    yAxis: {
      type: "value",
      axisLabel: { formatter: formatNumber },
    },
    series,
  };
}
