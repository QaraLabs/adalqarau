import { createFileRoute, useNavigate } from "@tanstack/react-router";
import { useState } from "react";
import { z } from "zod";
import { Label } from "@/components/ui/label";
import { Switch } from "@/components/ui/switch";
import { getVisualizationCopy } from "@/components/visualization/page/visualization-model";
import type { VisualizationSearch } from "@/components/visualization/page/visualization-route";
import { VISUALIZATION_PAGE_TABS } from "@/components/visualization/page/visualization-route";
import { VisualizationTabs } from "@/components/visualization/page/visualization-tabs";

export const Route = createFileRoute("/_auth/visualization")({
  validateSearch: z.object({
    tab: z.enum(VISUALIZATION_PAGE_TABS).optional().catch(undefined),
  }),
  component: VisualizationPage,
});

function VisualizationPage() {
  const copy = getVisualizationCopy();
  const [currentYear] = useState(() => new Date().getFullYear());
  const { tab } = Route.useSearch();
  const navigate = useNavigate({ from: Route.fullPath });
  const activePageTab = tab ?? "overview";
  const [showCurrentYear, setShowCurrentYear] = useState(
    () => new Date().getMonth() >= 3,
  );

  return (
    <div className="space-y-6">
      <div className="flex items-center justify-between gap-4">
        <div>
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
        onTabChange={(nextTab) =>
          navigate({
            search: (prev: VisualizationSearch) => ({
              ...prev,
              tab: nextTab,
            }),
          })
        }
        showCurrentYear={showCurrentYear}
      />
    </div>
  );
}
