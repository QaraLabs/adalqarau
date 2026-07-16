import { useMemo } from "react";
import { ErrorState, LoadingRows } from "@/components/data-state";
import { Button } from "@/components/ui/button";
import { Tabs, TabsList, TabsTrigger } from "@/components/ui/tabs";
import { useIndicatorAccessFlags } from "@/lib/api/indicators/risk-indicators";
import { isIndicatorAccessVerified } from "@/lib/api/query-keys";
import { useIndicatorsByYear, useMarketStats } from "@/lib/api/visualization";
import { useAuth } from "@/lib/auth-context";
import { m } from "@/paraglide/messages.js";
import type { VisualizationAccess } from "./visualization-access";
import type {
  VisualizationCopy,
  VisualizationPageTab,
} from "./visualization-model";
import { MethodsTab } from "./methods-tab";
import { NetworksTab } from "./networks-tab";
import { OverviewTab } from "./overview-tab";
import { RegionsTab } from "./regions-tab";
import { RiskTab } from "./risk-tab";
import { VISUALIZATION_PAGE_TABS } from "./visualization-model";

type VisualizationTabsProps = {
  activeTab: VisualizationPageTab;
  copy: VisualizationCopy;
  currentYear: number;
  onTabChange: (tab: VisualizationPageTab) => void;
  showCurrentYear: boolean;
};

export function VisualizationTabs({
  activeTab,
  copy,
  currentYear,
  onTabChange,
  showCurrentYear,
}: VisualizationTabsProps) {
  const { isAdmin, user } = useAuth();
  const indicatorAccessQuery = useIndicatorAccessFlags();
  const indicatorAccessVerified =
    isIndicatorAccessVerified(indicatorAccessQuery);
  const marketQuery = useMarketStats();
  const indicatorsByYearQuery = useIndicatorsByYear();
  const visualizationAccess = useMemo<VisualizationAccess>(
    () => ({
      isAdmin,
      flags: indicatorAccessVerified
        ? indicatorAccessQuery.data?.flags
        : undefined,
      regions: user?.regions,
    }),
    [
      indicatorAccessQuery.data?.flags,
      indicatorAccessVerified,
      isAdmin,
      user?.regions,
    ],
  );

  if (isAdmin && !indicatorAccessVerified) {
    if (indicatorAccessQuery.isError) {
      return (
        <div className="space-y-3">
          <ErrorState
            title={m.visualization_access_error_title()}
            description={m.visualization_access_error_description()}
          />
          <Button
            type="button"
            variant="outline"
            onClick={() => void indicatorAccessQuery.refetch()}
          >
            {m.common_retry()}
          </Button>
        </div>
      );
    }

    return <LoadingRows rows={3} />;
  }

  return (
    <Tabs
      value={activeTab}
      onValueChange={(value) => onTabChange(value as VisualizationPageTab)}
    >
      <TabsList>
        {VISUALIZATION_PAGE_TABS.map((pageTab) => (
          <TabsTrigger key={pageTab} value={pageTab}>
            {copy.pageTabs[pageTab]}
          </TabsTrigger>
        ))}
      </TabsList>

      <OverviewTab
        copy={copy}
        currentYear={currentYear}
        marketQuery={marketQuery}
        showCurrentYear={showCurrentYear}
      />
      <RiskTab
        access={visualizationAccess}
        copy={copy}
        currentYear={currentYear}
        indicatorsByYearQuery={indicatorsByYearQuery}
        marketQuery={marketQuery}
        showCurrentYear={showCurrentYear}
      />
      <RegionsTab
        access={visualizationAccess}
        copy={copy}
        currentYear={currentYear}
        indicatorsByYearQuery={indicatorsByYearQuery}
        showCurrentYear={showCurrentYear}
      />
      <MethodsTab
        copy={copy}
        currentYear={currentYear}
        showCurrentYear={showCurrentYear}
      />
      <NetworksTab copy={copy} />
    </Tabs>
  );
}
