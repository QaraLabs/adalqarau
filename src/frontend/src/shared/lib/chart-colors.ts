/**
 * Centralized color palette for visualization charts
 * All colors are chosen to be accessible and distinguishable
 */

// Core categorical colors for general data series
export const CHART_COLORS = {
  // Primary data series
  blue: "#3b82f6",
  green: "#10b981",
  amber: "#f59e0b",
  red: "#ef4444",
  violet: "#8b5cf6",
  pink: "#ec4899",
  cyan: "#06b6d4",
  lime: "#84cc16",
  orange: "#f97316",
  indigo: "#6366f1",
} as const;

// Semantic colors for specific data types
export const SEMANTIC_COLORS = {
  contracts: CHART_COLORS.blue,
  suppliers: CHART_COLORS.green,
  customers: CHART_COLORS.amber,
  allTenders: CHART_COLORS.blue,
  competitiveTenders: CHART_COLORS.green,
} as const;

// Colors mapped to specific indicators
export const INDICATOR_COLORS: Record<string, string> = {
  CONTRACT_SUM_INCREASE: CHART_COLORS.blue,
  CONTRACT_FRAGMENTATION: CHART_COLORS.lime,
  SUPER_DUMPING: CHART_COLORS.red,
  MINIMAL_DUMPING: CHART_COLORS.orange,
  ACCELERATED_PAYMENTS: CHART_COLORS.violet,
  ANOMALOUS_PRICES: CHART_COLORS.pink,
  PARTNERSHIP_INTENSITY: CHART_COLORS.green,
  JOINT_BIDDERS: CHART_COLORS.cyan,
};

// Ordered array of indicator colors (for index-based access when needed)
export const INDICATOR_COLOR_ARRAY = [
  CHART_COLORS.blue,
  CHART_COLORS.green,
  CHART_COLORS.amber,
  CHART_COLORS.red,
  CHART_COLORS.violet,
  CHART_COLORS.pink,
  CHART_COLORS.cyan,
  CHART_COLORS.lime,
  CHART_COLORS.orange,
  CHART_COLORS.indigo,
];

// Categorical colors for pie/donut charts with many segments
export const CATEGORICAL_COLORS = [
  "#60a5fa", // blue-400
  "#a3e635", // lime-400
  "#2563eb", // blue-600
  "#fb923c", // orange-400
  "#22d3ee", // cyan-400
  "#facc15", // yellow-400
  "#f87171", // red-400
  "#c084fc", // purple-400
  "#4ade80", // green-400
  "#818cf8", // indigo-400
];

/**
 * Generate distinct colors using HSL color space with golden angle distribution
 * Useful for dynamic data with unknown number of categories
 */
export function generateDistinctColors(count: number): string[] {
  const colors: string[] = [];
  const goldenAngle = 137.508;

  for (let i = 0; i < count; i++) {
    const hue = (i * goldenAngle) % 360;
    // Alternate saturation and lightness for more contrast
    const saturation = 65 + (i % 3) * 10;
    const lightness = 45 + (i % 4) * 8;
    colors.push(`hsl(${hue}, ${saturation}%, ${lightness}%)`);
  }

  return colors;
}

/**
 * Get color for a specific indicator by code
 */
export function getIndicatorColor(indicatorCode: string): string {
  return INDICATOR_COLORS[indicatorCode] || CHART_COLORS.blue;
}

/**
 * Get color by index from the categorical palette
 * Wraps around if index exceeds palette length
 */
export function getCategoricalColor(index: number): string {
  return (
    CATEGORICAL_COLORS[index % CATEGORICAL_COLORS.length] || CHART_COLORS.blue
  );
}
