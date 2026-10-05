import type {
  IndicatorAnalyticsKey,
  IndicatorFamily,
} from "@/lib/product-catalog";

export const VISUALIZATION_PAGE_TABS = [
  "overview",
  "risk",
  "regions",
  "methods",
  "networks",
] as const;

export type VisualizationPageTab = (typeof VISUALIZATION_PAGE_TABS)[number];

/**
 * Dashboard selection kept in the URL so a view can be shared and the browser
 * back button restores it. Every field is optional; tabs fall back to their
 * own defaults.
 */
export type VisualizationSearch = {
  tab?: VisualizationPageTab;
  /** Indicator family shown on the risk tab. */
  family?: IndicatorFamily;
  /** Single indicator compared across regions on the regions tab. */
  indicator?: IndicatorAnalyticsKey;
  /** Region selected on the regions tab. */
  region?: number;
  /** Financial year selected for drill-down. */
  year?: number;
};

export type VisualizationSearchUpdate = Partial<
  Omit<VisualizationSearch, "tab">
>;
