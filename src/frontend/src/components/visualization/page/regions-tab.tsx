import { Link } from "@tanstack/react-router";
import { ArrowRight, MapPin } from "lucide-react";
import { useEffect, useMemo, useState } from "react";
import { Button } from "@/components/ui/button";
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@/components/ui/card";
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select";
import { Skeleton } from "@/components/ui/skeleton";
import { TabsContent } from "@/components/ui/tabs";
import { Region } from "@/lib/api/proto";
import type { useIndicatorsByYear } from "@/lib/api/visualization";
import {
  useIndicatorsByRegion,
  useRegionalTrends,
} from "@/lib/api/visualization";
import { useRegionLabels } from "@/lib/bindings";
import { formatNumber } from "@/lib/formatters";
import { getLatestAvailableYear } from "@/lib/indicator-filters";
import type { VisualizationAccess } from "./visualization-access";
import type { IndicatorType, VisualizationCopy } from "./visualization-model";
import {
  getScopedVisualizationRegion,
  getVisualizationAvailabilityYears,
  sanitizeVisualizationIndicators,
} from "./visualization-access";
import {
  buildRegionalTrendsChart,
  buildRegionStackedChart,
  DEFAULT_HIDDEN_YEAR_INDICATORS,
  getRegionDisplayName,
  getRegionName,
  getTopIndicatorYearStat,
  getTopRegion,
} from "./visualization-model";
import {
  ActionSummaryCard,
  IndicatorActionCard,
  IndicatorTabs,
  LabeledSwitch,
  LegendAwareChart,
  SectionTitle,
} from "./visualization-shared";

type RegionsTabProps = {
  access: VisualizationAccess;
  copy: VisualizationCopy;
  currentYear: number;
  indicatorsByYearQuery: ReturnType<typeof useIndicatorsByYear>;
  showCurrentYear: boolean;
};

export function RegionsTab({
  access,
  copy,
  currentYear,
  indicatorsByYearQuery: { data: rawByYear },
  showCurrentYear,
}: RegionsTabProps) {
  const regionLabels = useRegionLabels();
  const scopedRegionId = getScopedVisualizationRegion(access.regions);
  const [selectedRegionId, setSelectedRegionId] = useState<string | undefined>(
    () => String(scopedRegionId ?? Region.ASTANA),
  );
  const [selectedRegionIndicatorType, setSelectedRegionIndicatorType] =
    useState<IndicatorType>("costPrices");
  const [selectedTrendsIndicatorType, setSelectedTrendsIndicatorType] =
    useState<IndicatorType>("costPrices");
  const [showNormalizedRegions, setShowNormalizedRegions] = useState(false);
  const [showLogScaleRegions, setShowLogScaleRegions] = useState(false);
  const [showNormalizedRegionTrends, setShowNormalizedRegionTrends] =
    useState(false);
  const [showLogScaleRegionTrends, setShowLogScaleRegionTrends] =
    useState(false);

  const numericRegionId = selectedRegionId
    ? Number(selectedRegionId)
    : undefined;
  const { data: rawRegionalTrends, isLoading: regionalTrendsLoading } =
    useRegionalTrends(numericRegionId);
  const regionalTrends = useMemo(
    () =>
      rawRegionalTrends && numericRegionId != null
        ? {
            ...rawRegionalTrends,
            indicators: sanitizeVisualizationIndicators(
              rawRegionalTrends.indicators,
              access,
              { type: "region", regionId: numericRegionId },
            ),
          }
        : rawRegionalTrends,
    [access, numericRegionId, rawRegionalTrends],
  );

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
  const indicatorYears = useMemo(
    () =>
      getVisualizationAvailabilityYears(
        byYear?.indicators,
        regionalTrends?.indicators,
        scopedRegionId != null,
      ),
    [byYear, regionalTrends?.indicators, scopedRegionId],
  );
  const visibleIndicatorYears = useMemo(
    () =>
      indicatorYears.filter((item) => showCurrentYear || item !== currentYear),
    [currentYear, indicatorYears, showCurrentYear],
  );
  const latestIndicatorYear = getLatestAvailableYear(visibleIndicatorYears);
  const { data: rawByRegion, isLoading: regionLoading } =
    useIndicatorsByRegion(latestIndicatorYear);
  const byRegion = useMemo(
    () =>
      rawByRegion
        ? {
            ...rawByRegion,
            regions: rawByRegion.regions.map((region) => ({
              ...region,
              indicators: sanitizeVisualizationIndicators(
                region.indicators,
                access,
                { type: "region", regionId: region.regionId },
              ),
            })),
          }
        : rawByRegion,
    [access, rawByRegion],
  );

  useEffect(() => {
    if (
      scopedRegionId != null &&
      !access.regions?.includes(Number(selectedRegionId))
    ) {
      setSelectedRegionId(String(scopedRegionId));
    }
  }, [access.regions, scopedRegionId, selectedRegionId]);

  useEffect(() => {
    if (byRegion?.regions.length && !selectedRegionId) {
      setSelectedRegionId(String(byRegion.regions[0]?.regionId));
    }
  }, [byRegion, selectedRegionId]);

  const regionOptions = byRegion?.regions ?? [];
  const regionStackedOption = buildRegionStackedChart(
    byRegion?.regions ?? [],
    selectedRegionIndicatorType,
    showNormalizedRegions,
    showLogScaleRegions,
    copy,
    regionLabels,
  );
  const regionalTrendsOption = buildRegionalTrendsChart(
    regionalTrends?.indicators ?? [],
    regionalTrends?.contracts10mByYears ?? [],
    regionalTrends?.directContractsByYears ?? [],
    regionalTrends?.items100kByYears ?? [],
    regionalTrends?.uniquePairsByYears ?? [],
    selectedTrendsIndicatorType,
    showNormalizedRegionTrends,
    showLogScaleRegionTrends,
    showCurrentYear,
    currentYear,
    copy,
  );
  const topRegion = getTopRegion(
    byRegion?.regions ?? [],
    selectedRegionIndicatorType,
    copy,
    regionLabels,
  );
  const topRegionalTrend = getTopIndicatorYearStat(
    regionalTrends?.indicators ?? [],
    selectedTrendsIndicatorType,
    showCurrentYear,
    currentYear,
    copy,
  );
  const selectedRegionName = selectedRegionId
    ? getRegionName(regionOptions, Number(selectedRegionId), copy, regionLabels)
    : undefined;

  return (
    <TabsContent value="regions" className="mt-4 space-y-4">
      <SectionTitle icon={MapPin} title={copy.regionalAnalysisSection} />
      <Card>
        <CardHeader className="flex-col gap-4 space-y-0 sm:flex-row sm:items-center sm:justify-between">
          <div>
            <CardTitle>{copy.indicatorsByRegionTitle}</CardTitle>
            <CardDescription>
              {showNormalizedRegions
                ? copy.normalizedRegionDescription
                : copy.totalRegionDescription}
            </CardDescription>
          </div>
          <div className="flex flex-wrap items-center gap-3">
            <IndicatorTabs
              value={selectedRegionIndicatorType}
              onChange={setSelectedRegionIndicatorType}
              copy={copy}
            />
            <LabeledSwitch
              id="normalized-regions"
              checked={showNormalizedRegions}
              onCheckedChange={setShowNormalizedRegions}
              label={copy.normalizedValues}
            />
            <LabeledSwitch
              id="log-scale-regions"
              checked={showLogScaleRegions}
              onCheckedChange={setShowLogScaleRegions}
              label={copy.logScale}
            />
          </div>
        </CardHeader>
        <CardContent>
          {regionLoading ? (
            <Skeleton className="h-[450px] w-full" />
          ) : (
            <LegendAwareChart
              option={regionStackedOption}
              className="h-[450px] w-full"
              defaultHiddenNames={[
                copy.indicators.ANOMALOUS_PRICES,
                ...DEFAULT_HIDDEN_YEAR_INDICATORS,
              ]}
            />
          )}
        </CardContent>
      </Card>

      <Card>
        <CardHeader className="flex-col gap-4 space-y-0 sm:flex-row sm:items-center sm:justify-between">
          <div>
            <CardTitle>{copy.regionalTrendsTitle}</CardTitle>
            <CardDescription>
              {showNormalizedRegionTrends
                ? copy.normalizedRegionalTrendsDescription
                : copy.regionalTrendsDescription}
            </CardDescription>
          </div>
          <div className="flex flex-wrap items-center gap-3">
            <IndicatorTabs
              value={selectedTrendsIndicatorType}
              onChange={setSelectedTrendsIndicatorType}
              copy={copy}
            />
            <LabeledSwitch
              id="normalized-region-trends"
              checked={showNormalizedRegionTrends}
              onCheckedChange={setShowNormalizedRegionTrends}
              label={copy.normalizedValues}
            />
            <LabeledSwitch
              id="log-scale-region-trends"
              checked={showLogScaleRegionTrends}
              onCheckedChange={setShowLogScaleRegionTrends}
              label={copy.logScale}
            />
            <Select
              value={selectedRegionId ?? ""}
              onValueChange={setSelectedRegionId}
            >
              <SelectTrigger className="w-[260px]">
                <SelectValue placeholder={copy.selectRegion} />
              </SelectTrigger>
              <SelectContent>
                {regionOptions.map((region) => (
                  <SelectItem
                    key={region.regionId}
                    value={String(region.regionId)}
                  >
                    {getRegionDisplayName(region, copy, regionLabels)}
                  </SelectItem>
                ))}
              </SelectContent>
            </Select>
          </div>
        </CardHeader>
        <CardContent>
          {!selectedRegionId ? (
            <div className="flex h-[450px] items-center justify-center bg-muted text-lg text-muted-foreground">
              {copy.selectRegionPrompt}
            </div>
          ) : regionalTrendsLoading ? (
            <Skeleton className="h-[450px] w-full" />
          ) : (
            <LegendAwareChart
              option={regionalTrendsOption}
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
        <ActionSummaryCard
          icon={MapPin}
          title={copy.topRegionTitle}
          description={
            topRegion
              ? `${topRegion.name}: ${copy.indicatorCount(formatNumber(topRegion.total))}`
              : copy.noRegionData
          }
          meta={copy.openRegionContractsMeta}
          action={
            topRegion ? (
              <Button asChild size="sm" variant="outline">
                <Link
                  to="/suspicious-contracts"
                  search={{
                    regionId: topRegion.regionId,
                    sortBy: "score",
                    sortOrder: "desc",
                  }}
                >
                  {copy.regionContracts}
                  <ArrowRight data-icon="inline-end" />
                </Link>
              </Button>
            ) : null
          }
        />
        <IndicatorActionCard
          stat={topRegionalTrend}
          title={
            selectedRegionName
              ? copy.activeIndicator(selectedRegionName)
              : copy.activeRegionIndicator
          }
          fallback={copy.selectRegionForTrend}
          copy={copy}
        />
      </div>
    </TabsContent>
  );
}
