import { useMemo } from "react";
import { Tabs, TabsList, TabsTrigger } from "@/components/ui/tabs";
import { useIndicatorsByYear, useMarketStats } from "@/lib/api/visualization";
import { useAuth } from "@/lib/auth-context";
import type { VisualizationAccess } from "./visualization-access";
import type { VisualizationCopy } from "./visualization-model";
import type {
  VisualizationPageTab,
  VisualizationSearch,
  VisualizationSearchUpdate,
} from "./visualization-route";
import { MethodsTab } from "./methods-tab";
import { NetworksTab } from "./networks-tab";
import { OverviewTab } from "./overview-tab";
import { RegionsTab } from "./regions-tab";
import { RiskTab } from "./risk-tab";
import { VISUALIZATION_PAGE_TABS } from "./visualization-route";

type VisualizationTabsProps = {
  activeTab: VisualizationPageTab;
  copy: VisualizationCopy;
  currentYear: number;
  search: VisualizationSearch;
  onTabChange: (tab: VisualizationPageTab) => void;
  onSearchChange: (update: VisualizationSearchUpdate) => void;
  showCurrentYear: boolean;
};

export function VisualizationTabs({
  activeTab,
  copy,
  currentYear,
  search,
  onTabChange,
  onSearchChange,
  showCurrentYear,
}: VisualizationTabsProps) {
  const { isAdmin, user } = useAuth();
  const marketQuery = useMarketStats();
  const needsIndicatorsByYear = activeTab === "risk" || activeTab === "regions";
  const indicatorsByYearQuery = useIndicatorsByYear(needsIndicatorsByYear);
  const visualizationAccess = useMemo<VisualizationAccess>(
    () => ({
      isAdmin,
      regions: user?.regions,
    }),
    [isAdmin, user?.regions],
  );

  return (
    <Tabs
      value={activeTab}
      onValueChange={(value) => onTabChange(value as VisualizationPageTab)}
    >
      <div className="max-w-full overflow-x-auto pb-1">
        <TabsList variant="line" className="min-w-max">
          {VISUALIZATION_PAGE_TABS.map((pageTab) => (
            <TabsTrigger key={pageTab} value={pageTab}>
              {copy.pageTabs[pageTab]}
            </TabsTrigger>
          ))}
        </TabsList>
      </div>

      {activeTab === "overview" ? (
        <OverviewTab
          copy={copy}
          currentYear={currentYear}
          marketQuery={marketQuery}
          showCurrentYear={showCurrentYear}
        />
      ) : null}
      {activeTab === "risk" ? (
        <RiskTab
          access={visualizationAccess}
          copy={copy}
          currentYear={currentYear}
          indicatorsByYearQuery={indicatorsByYearQuery}
          marketQuery={marketQuery}
          search={search}
          onSearchChange={onSearchChange}
          showCurrentYear={showCurrentYear}
        />
      ) : null}
      {activeTab === "regions" ? (
        <RegionsTab
          access={visualizationAccess}
          copy={copy}
          currentYear={currentYear}
          indicatorsByYearQuery={indicatorsByYearQuery}
          search={search}
          onSearchChange={onSearchChange}
          showCurrentYear={showCurrentYear}
        />
      ) : null}
      {activeTab === "methods" ? (
        <MethodsTab
          copy={copy}
          currentYear={currentYear}
          showCurrentYear={showCurrentYear}
        />
      ) : null}
      {activeTab === "networks" ? <NetworksTab copy={copy} /> : null}
    </Tabs>
  );
}
