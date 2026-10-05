import { createFileRoute, useNavigate } from "@tanstack/react-router";
import { useMemo, useState } from "react";
import { z } from "zod";
import { Label } from "@/components/ui/label";
import { Switch } from "@/components/ui/switch";
import { getVisualizationCopy } from "@/components/visualization/page/visualization-model";
import type {
  VisualizationSearch,
  VisualizationSearchUpdate,
} from "@/components/visualization/page/visualization-route";
import { VISUALIZATION_PAGE_TABS } from "@/components/visualization/page/visualization-route";
import { VisualizationTabs } from "@/components/visualization/page/visualization-tabs";
import type { IndicatorAnalyticsKey } from "@/lib/product-catalog";
import {
  PRODUCT_INDICATORS,
  PRODUCT_INDICATORS_BY_FAMILY,
} from "@/lib/product-catalog";

const INDICATOR_FAMILIES = Object.keys(PRODUCT_INDICATORS_BY_FAMILY) as [
  keyof typeof PRODUCT_INDICATORS_BY_FAMILY,
  ...(keyof typeof PRODUCT_INDICATORS_BY_FAMILY)[],
];
const INDICATOR_KEYS = PRODUCT_INDICATORS.map(
  (indicator) => indicator.analyticsKey,
) as [IndicatorAnalyticsKey, ...IndicatorAnalyticsKey[]];

/** URL state of the statistics page; also accepted by the old address. */
export const statisticsSearchSchema = z.object({
  tab: z.enum(VISUALIZATION_PAGE_TABS).optional().catch(undefined),
  family: z.enum(INDICATOR_FAMILIES).optional().catch(undefined),
  indicator: z.enum(INDICATOR_KEYS).optional().catch(undefined),
  region: z.number().int().optional().catch(undefined),
  year: z.number().int().optional().catch(undefined),
});

export const Route = createFileRoute("/_auth/statistics")({
  validateSearch: statisticsSearchSchema,
  component: StatisticsPage,
});

function StatisticsPage() {
  // Changing the locale reloads the page, so the copy is fixed for its life
  // and stays referentially stable for memoized chart options.
  const copy = useMemo(() => getVisualizationCopy(), []);
  const [currentYear] = useState(() => new Date().getFullYear());
  const search = Route.useSearch();
  const navigate = useNavigate({ from: Route.fullPath });
  const activePageTab = search.tab ?? "overview";
  const [showCurrentYear, setShowCurrentYear] = useState(
    () => new Date().getMonth() >= 3,
  );

  return (
    <div className="space-y-6">
      <div className="flex flex-wrap items-center justify-between gap-4">
        <div className="min-w-0">
          <h2 className="text-xl font-semibold">{copy.title}</h2>
          <p className="mt-0.5 text-sm text-muted-foreground">
            {copy.description}
          </p>
        </div>
        <div className="flex items-center gap-2">
          <Switch
            id="show-current-year"
            checked={showCurrentYear}
            onCheckedChange={setShowCurrentYear}
          />
          <Label htmlFor="show-current-year" className="cursor-pointer">
            {copy.showCurrentYear(currentYear)}
          </Label>
        </div>
      </div>

      <VisualizationTabs
        activeTab={activePageTab}
        copy={copy}
        currentYear={currentYear}
        search={search}
        onTabChange={(nextTab) =>
          navigate({
            search: (prev: VisualizationSearch) => ({
              ...prev,
              tab: nextTab,
            }),
          })
        }
        onSearchChange={(update: VisualizationSearchUpdate) =>
          navigate({
            search: (prev: VisualizationSearch) => ({ ...prev, ...update }),
            replace: true,
          })
        }
        showCurrentYear={showCurrentYear}
      />
    </div>
  );
}
