import { Link } from "@tanstack/react-router";
import { AlertTriangle, ArrowRight, FileSearch } from "lucide-react";
import { useMemo, useState } from "react";
import { Button } from "@/components/ui/button";
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@/components/ui/card";
import { Skeleton } from "@/components/ui/skeleton";
import { TabsContent } from "@/components/ui/tabs";
import type {
  useIndicatorsByYear,
  useMarketStats,
} from "@/lib/api/visualization";
import type { VisualizationAccess } from "./visualization-access";
import type { IndicatorType, VisualizationCopy } from "./visualization-model";
import { sanitizeVisualizationIndicators } from "./visualization-access";
import {
  buildIndicatorYearChart,
  DEFAULT_HIDDEN_YEAR_INDICATORS,
  getTopIndicatorYearStat,
} from "./visualization-model";
import {
  ActionSummaryCard,
  IndicatorActionCard,
  IndicatorTabs,
  LabeledSwitch,
  LegendAwareChart,
  SectionTitle,
} from "./visualization-shared";

type RiskTabProps = {
  access: VisualizationAccess;
  copy: VisualizationCopy;
  currentYear: number;
  indicatorsByYearQuery: ReturnType<typeof useIndicatorsByYear>;
  marketQuery: ReturnType<typeof useMarketStats>;
  showCurrentYear: boolean;
};

export function RiskTab({
  access,
  copy,
  currentYear,
  indicatorsByYearQuery: { data: rawByYear, isLoading: yearLoading },
  marketQuery: { data: marketStats },
  showCurrentYear,
}: RiskTabProps) {
  const [selectedIndicatorType, setSelectedIndicatorType] =
    useState<IndicatorType>("costPrices");
  const [showNormalizedIndicators, setShowNormalizedIndicators] =
    useState(false);
  const [showLogScaleIndicators, setShowLogScaleIndicators] = useState(false);
  const byYear = useMemo(
    () =>
      rawByYear
        ? {
            ...rawByYear,
            indicators: sanitizeVisualizationIndicators(
              rawByYear.indicators,
              access,
              { type: "national" },
            ),
          }
        : rawByYear,
    [access, rawByYear],
  );
  const indicatorYearOption = buildIndicatorYearChart(
    byYear?.indicators ?? [],
    marketStats?.years ?? [],
    selectedIndicatorType,
    showNormalizedIndicators,
    showLogScaleIndicators,
    showCurrentYear,
    currentYear,
    copy,
  );
  const topYearIndicator = getTopIndicatorYearStat(
    byYear?.indicators ?? [],
    selectedIndicatorType,
    showCurrentYear,
    currentYear,
    copy,
  );

  return (
    <TabsContent value="risk" className="mt-4 space-y-4">
      <SectionTitle icon={AlertTriangle} title={copy.indicatorTrendsSection} />
      <Card>
        <CardHeader className="flex-col gap-4 space-y-0 sm:flex-row sm:items-center sm:justify-between">
          <div>
            <CardTitle>{copy.indicatorsByYearTitle}</CardTitle>
            <CardDescription>
              {copy.indicatorsByYearDescription}
            </CardDescription>
          </div>
          <div className="flex flex-wrap items-center gap-3">
            <IndicatorTabs
              value={selectedIndicatorType}
              onChange={setSelectedIndicatorType}
              copy={copy}
            />
            <LabeledSwitch
              id="normalized-indicators"
              checked={showNormalizedIndicators}
              onCheckedChange={setShowNormalizedIndicators}
              label={copy.normalizedValues}
            />
            <LabeledSwitch
              id="log-scale-indicators"
              checked={showLogScaleIndicators}
              onCheckedChange={setShowLogScaleIndicators}
              label={copy.logScale}
            />
          </div>
        </CardHeader>
        <CardContent>
          {yearLoading ? (
            <Skeleton className="h-[450px] w-full" />
          ) : (
            <LegendAwareChart
              option={indicatorYearOption}
              className="h-[450px] w-full"
              defaultHiddenNames={[
                copy.indicators.ANOMALOUS_PRICES,
                ...DEFAULT_HIDDEN_YEAR_INDICATORS,
              ]}
            />
          )}
        </CardContent>
      </Card>
      <div className="grid gap-3 lg:grid-cols-2">
        <IndicatorActionCard
          stat={topYearIndicator}
          title={copy.topYearIndicatorTitle}
          fallback={copy.noIndicatorData}
          copy={copy}
        />
        <ActionSummaryCard
          icon={FileSearch}
          title={copy.suspiciousContractsTitle}
          description={copy.suspiciousContractsDescription}
          meta={copy.suspiciousContractsMeta}
          action={
            <Button asChild size="sm" variant="outline">
              <Link
                to="/suspicious-contracts"
                search={{ sortBy: "score", sortOrder: "desc" }}
              >
                {copy.open}
                <ArrowRight data-icon="inline-end" />
              </Link>
            </Button>
          }
        />
      </div>
    </TabsContent>
  );
}
