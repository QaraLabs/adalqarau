export const VISUALIZATION_PAGE_TABS = [
  "overview",
  "risk",
  "regions",
  "methods",
  "networks",
] as const;

export type VisualizationPageTab = (typeof VISUALIZATION_PAGE_TABS)[number];

export type VisualizationSearch = {
  tab?: VisualizationPageTab;
};
