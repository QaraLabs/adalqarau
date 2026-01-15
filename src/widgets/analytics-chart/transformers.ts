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
      formatter: (params: unknown) => {
        const p = params as { seriesName: string; value: number; axisValue: string; color: string }[];
        if (!p?.length || !p[0]) return "";
        let result = `<b>${p[0].axisValue}</b><br/>`;
        // Filter out entries with value 0
        p.filter((item) => item.value > 0).forEach((item) => {
          result += `<span style="display:inline-block;margin-right:4px;border-radius:10px;width:10px;height:10px;background-color:${item.color};"></span>${item.seriesName}: <b>${item.value.toLocaleString('ru-RU')}</b><br/>`;
        });
        return result;
      },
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

// ============================================
// NORMALIZED TRANSFORMERS (for correlation analysis)
// ============================================

/**
 * Min-max normalization helper: scales values to 0-100 range
 */
function minMaxNormalize(values: number[]): number[] {
  const min = Math.min(...values);
  const max = Math.max(...values);
  if (max === min) return values.map(() => 50); // All same values -> 50%
  return values.map((v) => ((v - min) / (max - min)) * 100);
}

/**
 * Transform indicators by region data to NORMALIZED stacked bar chart
 * Shows indicators per 1000 contracts for each region
 */
export function transformIndicatorsByRegionNormalized(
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
      data: sortedRegions.map((region) => {
        const count = Number(region.indicators?.[index]?.count || 0);
        const total = Number(region.totalContracts || 1);
        // Per 1000 contracts
        return Number(((count / total) * 1000).toFixed(2));
      }),
      itemStyle: { color: INDICATOR_COLORS[ind.indicator || ""] || "#64748b" },
    }),
  );

  return {
    tooltip: {
      trigger: "axis",
      axisPointer: { type: "shadow" },
      formatter: (params: unknown) => {
        const p = params as { seriesName: string; value: number; axisValue: string; dataIndex: number; color: string }[];
        if (!p?.length || !p[0]) return "";
        const region = sortedRegions[p[0].dataIndex];
        let result = `<b>${p[0].axisValue}</b><br/>`;
        result += `<span style="color:#888">Всего договоров: ${formatNumber(Number(region?.totalContracts || 0))}</span><br/><br/>`;
        p.forEach((item) => {
          result += `<span style="display:inline-block;margin-right:4px;border-radius:10px;width:10px;height:10px;background-color:${item.color};"></span>${item.seriesName}: <b>${item.value.toFixed(1)}</b> на 1000 дог.<br/>`;
        });
        return result;
      },
    },
    legend: { type: "scroll", bottom: 0, data: indicatorNames },
    grid: baseGrid,
    xAxis: {
      type: "category",
      data: regionNames,
      axisLabel: { rotate: 45, fontSize: 10 },
    },
    yAxis: {
      type: "value",
      name: "На 1000 дог.",
      axisLabel: { formatter: (v: number) => v.toFixed(0) },
    },
    series,
  };
}

/**
 * Transform indicators by year data to NORMALIZED line chart
 * All indicators scaled to 0-100% for correlation comparison
 */
export function transformIndicatorsByYearNormalized(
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

    const rawValues = years.map((year) => yearMap.get(year) || 0);
    const normalizedValues = minMaxNormalize(rawValues);

    return {
      name: indicator.label || indicator.indicator,
      type: "line",
      smooth: true,
      data: normalizedValues.map((v) => Number(v.toFixed(1))),
      itemStyle: {
        color: INDICATOR_COLORS[indicator.indicator || ""] || "#64748b",
      },
      lineStyle: { width: 2 },
    };
  });

  return {
    tooltip: {
      trigger: "axis",
      axisPointer: { type: "cross" },
      formatter: (params: unknown) => {
        const p = params as { seriesName: string; value: number; axisValue: string }[];
        if (!p?.length || !p[0]) return "";
        let result = `<b>${p[0].axisValue}</b><br/>`;
        p.forEach((item) => {
          result += `${item.seriesName}: <b>${item.value}%</b><br/>`;
        });
        return result;
      },
    },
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
      name: "Норм. %",
      min: 0,
      max: 100,
      axisLabel: { formatter: (v: number) => `${v}%` },
    },
    series,
  };
}

/**
 * Transform market stats data to NORMALIZED (year-over-year growth %)
 */
export function transformMarketStatsNormalized(
  data: components["schemas"]["home.v1.GetMarketStatsByYearResponse"],
): EChartsOption {
  if (!data.years || data.years.length < 2) return {};

  const years = data.years.map((y) => String(y.year));
  const contracts = data.years.map((y) => Number(y.contractCount || 0));
  const suppliers = data.years.map((y) => Number(y.uniqueSuppliers || 0));
  const customers = data.years.map((y) => Number(y.uniqueCustomers || 0));

  // Calculate year-over-year growth rates
  const calcGrowth = (values: number[]): number[] => {
    return values.map((v, i) => {
      if (i === 0) return 0;
      const prev = values[i - 1] ?? 0;
      if (prev === 0) return 0;
      return Number((((v - prev) / prev) * 100).toFixed(1));
    });
  };

  const contractsGrowth = calcGrowth(contracts);
  const suppliersGrowth = calcGrowth(suppliers);
  const customersGrowth = calcGrowth(customers);

  return {
    tooltip: {
      trigger: "axis",
      axisPointer: { type: "cross" },
      formatter: (params: unknown) => {
        const p = params as { seriesName: string; value: number; axisValue: string }[];
        if (!p?.length || !p[0]) return "";
        let result = `<b>${p[0].axisValue}</b><br/>`;
        p.forEach((item) => {
          const sign = item.value > 0 ? "+" : "";
          result += `${item.seriesName}: <b>${sign}${item.value}%</b><br/>`;
        });
        return result;
      },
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
    yAxis: {
      type: "value",
      name: "Рост %",
      axisLabel: { formatter: (v: number) => `${v > 0 ? "+" : ""}${v}%` },
    },
    series: [
      {
        name: "Контракты",
        type: "line",
        smooth: true,
        data: contractsGrowth,
        itemStyle: { color: "#3b82f6" },
      },
      {
        name: "Поставщики",
        type: "line",
        smooth: true,
        data: suppliersGrowth,
        itemStyle: { color: "#22c55e" },
      },
      {
        name: "Заказчики",
        type: "line",
        smooth: true,
        data: customersGrowth,
        itemStyle: { color: "#f97316" },
      },
    ],
  };
}

/**
 * Transform high-risk cobidders to NORMALIZED (vs total contracts)
 */
export function transformHighRiskCobiddersNormalized(
  data: components["schemas"]["home.v1.GetHighRiskCobiddersByYearResponse"],
): EChartsOption {
  if (!data.years) return {};

  const years = data.years.map((y) => String(y.year));
  const pairCounts = data.years.map((y) => Number(y.pairCount || 0));

  // Min-max normalize
  const normalizedCounts = minMaxNormalize(pairCounts);

  return {
    tooltip: {
      trigger: "axis",
      axisPointer: { type: "shadow" },
      formatter: (params: unknown) => {
        const p = params as { name: string; value: number; dataIndex: number }[];
        if (!p?.[0]) return "";
        const absValue = pairCounts[p[0].dataIndex] ?? 0;
        return `${p[0].name}<br/>Норм. индекс: <b>${p[0].value.toFixed(1)}%</b><br/>Абс. значение: ${formatNumber(absValue)}`;
      },
    },
    grid: baseGrid,
    xAxis: {
      type: "category",
      data: years,
    },
    yAxis: {
      type: "value",
      name: "Норм. %",
      min: 0,
      max: 100,
      axisLabel: { formatter: (v: number) => `${v}%` },
    },
    series: [
      {
        type: "bar",
        data: normalizedCounts.map((v) => Number(v.toFixed(1))),
        itemStyle: { color: "#ef4444" },
      },
    ],
  };
}
