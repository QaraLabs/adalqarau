import { Link } from "@tanstack/react-router";
import { ArrowRight } from "lucide-react";
import { useEffect, useMemo, useState } from "react";
import { EmptyState, RetryableErrorState } from "@/components/data-state";
import { Page } from "@/components/page-shell";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Checkbox } from "@/components/ui/checkbox";
import {
  Popover,
  PopoverContent,
  PopoverTrigger,
} from "@/components/ui/popover";
import { TabsContent } from "@/components/ui/tabs";
import { useProcurementByTradeMethod } from "@/lib/api/visualization";
import { formatNumber, formatPercent } from "@/lib/formatters";
import { useLocale } from "@/lib/locale-context";
import { m } from "@/paraglide/messages.js";
import type { VisualizationCopy } from "./visualization-model";
import { AggregatesFreshness } from "./indicator-rate-panels";
import {
  buildTradeMethodAreaChart,
  buildTradeMethodStackedBarChart,
  categoricalColor,
  OTHER_SERIES_COLOR,
  getTopTradeMethod,
  getTradeMethodDisplayName,
  sumYearCounts,
} from "./visualization-model";
import { ActionSummaryCard, ChartCard } from "./visualization-shared";

type MethodsTabProps = {
  copy: VisualizationCopy;
  currentYear: number;
  showCurrentYear: boolean;
};

/** Methods selected by default and given their own color; the rest are gray. */
const METHOD_COLOR_SLOTS = 5;

export function MethodsTab({
  copy,
  currentYear,
  showCurrentYear,
}: MethodsTabProps) {
  const { locale } = useLocale();
  const [selectedMethods, setSelectedMethods] = useState<
    Record<string, boolean>
  >({});
  const [initializedMethodSelection, setInitializedMethodSelection] =
    useState(false);
  const tradeMethodQuery = useProcurementByTradeMethod();
  const { data: tradeMethod, isPending: tradeLoading } = tradeMethodQuery;

  useEffect(() => {
    if (!tradeMethod?.tradeMethods.length || initializedMethodSelection) return;
    const sorted = [...tradeMethod.tradeMethods].sort(
      (a, b) =>
        sumYearCounts(b.years, true, currentYear) -
        sumYearCounts(a.years, true, currentYear),
    );
    const nextSelection: Record<string, boolean> = {};
    sorted.slice(0, METHOD_COLOR_SLOTS).forEach((item) => {
      if (item.tradeMethod) nextSelection[item.tradeMethod] = true;
    });
    setSelectedMethods(nextSelection);
    setInitializedMethodSelection(true);
  }, [tradeMethod, initializedMethodSelection, currentYear]);

  const allTradeMethods =
    tradeMethod?.tradeMethods
      .map((item) => item.tradeMethod)
      .filter((item): item is string => Boolean(item))
      .sort() ?? [];
  const tradeMethodLabels = new Map(
    (tradeMethod?.tradeMethods ?? [])
      .filter((item) => item.tradeMethod)
      .map((item) => [
        item.tradeMethod,
        getTradeMethodDisplayName(item, locale),
      ]),
  );
  const selectedMethodsCount =
    Object.values(selectedMethods).filter(Boolean).length;
  const methodBadgeText =
    selectedMethodsCount === 0
      ? "0"
      : selectedMethodsCount === allTradeMethods.length
        ? copy.all
        : `${selectedMethodsCount}/${allTradeMethods.length}`;
  // Colors follow each method's rank by total volume, so a method keeps its
  // color when the selection changes; methods past the palette share gray.
  const tradeMethodsList = tradeMethod?.tradeMethods;
  const methodColorMap = useMemo(
    () =>
      new Map(
        [...(tradeMethodsList ?? [])]
          .sort(
            (a, b) =>
              sumYearCounts(b.years, true, currentYear) -
              sumYearCounts(a.years, true, currentYear),
          )
          .filter((item) => item.tradeMethod)
          .map((item, index) => [
            item.tradeMethod,
            index < METHOD_COLOR_SLOTS
              ? categoricalColor(index)
              : OTHER_SERIES_COLOR,
          ]),
      ),
    [tradeMethodsList, currentYear],
  );
  const filteredTradeMethods = useMemo(
    () =>
      tradeMethodsList?.filter(
        (item) => item.tradeMethod && selectedMethods[item.tradeMethod],
      ) ?? [],
    [tradeMethodsList, selectedMethods],
  );
  const topTradeMethod = getTopTradeMethod(
    filteredTradeMethods,
    showCurrentYear,
    currentYear,
    locale,
  );

  const stackedBarOption = useMemo(
    () =>
      buildTradeMethodStackedBarChart(
        filteredTradeMethods,
        methodColorMap,
        showCurrentYear,
        currentYear,
        locale,
        copy,
      ),
    [
      filteredTradeMethods,
      methodColorMap,
      showCurrentYear,
      currentYear,
      locale,
      copy,
    ],
  );
  const areaOption = useMemo(
    () =>
      buildTradeMethodAreaChart(
        filteredTradeMethods,
        methodColorMap,
        showCurrentYear,
        currentYear,
        locale,
        copy,
      ),
    [
      filteredTradeMethods,
      methodColorMap,
      showCurrentYear,
      currentYear,
      locale,
      copy,
    ],
  );

  return (
    <TabsContent value="methods" className="mt-4 space-y-4">
      <div className="flex items-center justify-between gap-3">
        <Page.SectionHeading>{copy.tradeMethodsSection}</Page.SectionHeading>
        <Popover>
          <PopoverTrigger asChild>
            <Button variant="outline">
              {copy.tradeMethodsSection}
              <Badge
                variant={
                  selectedMethodsCount === allTradeMethods.length
                    ? "default"
                    : "secondary"
                }
                className="ml-2"
              >
                {methodBadgeText}
              </Badge>
            </Button>
          </PopoverTrigger>
          <PopoverContent className="w-80 p-0" align="end">
            <div className="flex items-center justify-between border-b p-3">
              <span className="text-sm font-medium">{copy.chooseMethods}</span>
              <div className="flex gap-1">
                <Button
                  variant="ghost"
                  size="sm"
                  onClick={() =>
                    setSelectedMethods(
                      Object.fromEntries(
                        allTradeMethods.map((method) => [method, true]),
                      ),
                    )
                  }
                >
                  {copy.all}
                </Button>
                <Button
                  variant="ghost"
                  size="sm"
                  onClick={() =>
                    setSelectedMethods(
                      Object.fromEntries(
                        allTradeMethods.map((method) => [method, false]),
                      ),
                    )
                  }
                >
                  {copy.clear}
                </Button>
              </div>
            </div>
            <div className="max-h-[300px] overflow-y-auto p-2">
              {allTradeMethods.map((method) => (
                <label
                  key={method}
                  className="flex cursor-pointer items-center gap-2 rounded-md px-2 py-1.5 hover:bg-muted"
                >
                  <Checkbox
                    checked={Boolean(selectedMethods[method])}
                    onCheckedChange={() =>
                      setSelectedMethods((prev) => ({
                        ...prev,
                        [method]: !prev[method],
                      }))
                    }
                  />
                  <span
                    className="h-3 w-3 shrink-0 rounded-sm"
                    style={{
                      backgroundColor:
                        methodColorMap.get(method) ?? OTHER_SERIES_COLOR,
                    }}
                  />
                  <span className="truncate text-sm">
                    {tradeMethodLabels.get(method) ?? method}
                  </span>
                </label>
              ))}
            </div>
          </PopoverContent>
        </Popover>
      </div>

      <AggregatesFreshness lastUpdated={tradeMethod?.lastUpdated} />
      {tradeMethodQuery.isError ? (
        <RetryableErrorState
          title={copy.loadError}
          onRetry={() => void tradeMethodQuery.refetch()}
        />
      ) : tradeMethod && tradeMethod.tradeMethods.length === 0 ? (
        <EmptyState title={m.visualization_no_market_data()} />
      ) : null}

      <div className="grid gap-6 lg:grid-cols-2">
        <ChartCard
          title={copy.contractsByMethodTitle}
          description={copy.contractsByMethodDescription}
          option={stackedBarOption}
          height="400px"
          loading={tradeLoading}
        />
        <ChartCard
          title={copy.methodShareTitle}
          description={copy.methodShareDescription}
          option={areaOption}
          height="400px"
          formatValue={(value) => formatPercent(value, 2)}
          loading={tradeLoading}
        />
      </div>

      <div className="grid gap-3 lg:grid-cols-2">
        <ActionSummaryCard
          title={copy.topTradeMethodTitle}
          description={
            topTradeMethod
              ? `${topTradeMethod.displayName}: ${copy.contractCount(formatNumber(topTradeMethod.count))}`
              : copy.noTradeMethodSelected
          }
          meta={
            topTradeMethod
              ? copy.tradeMethodPeak(topTradeMethod.year)
              : copy.tradeMethodFilterMeta
          }
          action={
            topTradeMethod ? (
              <Button asChild size="sm" variant="outline">
                <Link
                  to="/suspicious-contracts"
                  search={{
                    faktTradeMethod: topTradeMethod.tradeMethod,
                    sortBy: "score",
                    sortOrder: "desc",
                  }}
                >
                  {m.visualization_method_contracts_link()}
                  <ArrowRight data-icon="inline-end" />
                </Link>
              </Button>
            ) : null
          }
        />
        <ActionSummaryCard
          title={copy.jointBiddersTitle}
          description={copy.jointBiddersDescription}
          meta={copy.jointBiddersMeta}
          action={
            <Button asChild size="sm" variant="outline">
              <Link to="/indicators/joint-bidders" search={{}}>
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
