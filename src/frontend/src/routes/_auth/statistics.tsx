import { createFileRoute, useNavigate } from "@tanstack/react-router";
import { useMemo, useState } from "react";
import { z } from "zod";
import { Page } from "@/components/page-shell";
import { Label } from "@/components/ui/label";
import { Switch } from "@/components/ui/switch";
import { getVisualizationCopy } from "@/components/visualization/page/visualization-model";
import type {
  VisualizationSearch,
  VisualizationSearchUpdate,
} from "@/components/visualization/page/visualization-route";
import { VISUALIZATION_PAGE_TABS } from "@/components/visualization/page/visualization-route";
import { VisualizationTabs } from "@/components/visualization/page/visualization-tabs";
import { almatyCalendar } from "@/lib/formatters";
import { pageHead } from "@/lib/page-title";
import type { IndicatorAnalyticsKey } from "@/lib/product-catalog";
import {
  PRODUCT_INDICATORS,
  PRODUCT_INDICATORS_BY_FAMILY,
} from "@/lib/product-catalog";
import { m } from "@/paraglide/messages.js";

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
  head: () => pageHead(m.common_visualization()),
  component: StatisticsPage,
});

function StatisticsPage() {
  // Changing the locale reloads the page, so the copy is fixed for its life
  // and stays referentially stable for memoized chart options.
  const copy = useMemo(() => getVisualizationCopy(), []);
  const [currentYear] = useState(() => almatyCalendar(new Date()).year);
  const search = Route.useSearch();
  const navigate = useNavigate({ from: Route.fullPath });
  const activePageTab = search.tab ?? "overview";
  const [showCurrentYear, setShowCurrentYear] = useState(
    () => almatyCalendar(new Date()).month >= 4,
  );

  return (
    <Page>
      <Page.Header>
        <Page.Intro>
          <Page.Heading>{copy.title}</Page.Heading>
          <Page.Description>{copy.description}</Page.Description>
        </Page.Intro>
        <Page.Actions>
          <Switch
            id="show-current-year"
            checked={showCurrentYear}
            onCheckedChange={setShowCurrentYear}
          />
          <Label htmlFor="show-current-year" className="cursor-pointer">
            {copy.showCurrentYear(currentYear)}
          </Label>
        </Page.Actions>
      </Page.Header>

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
    </Page>
  );
}
