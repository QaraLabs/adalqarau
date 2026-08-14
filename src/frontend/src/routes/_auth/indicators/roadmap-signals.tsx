import { createFileRoute, useNavigate } from "@tanstack/react-router";
import { z } from "zod";
import { FilterField } from "@/components/filter-layout";
import { IndicatorLayout } from "@/components/indicators/indicator-layout";
import { RoadmapSignalsTable } from "@/components/indicators/roadmap-signals-table";
import { Input } from "@/components/ui/input";
import { Tabs, TabsList, TabsTrigger } from "@/components/ui/tabs";
import { useRiskIndicatorFilterOptions } from "@/lib/api/indicators/risk-indicators";
import {
  ROADMAP_INDICATORS,
  useRoadmapSignals,
} from "@/lib/api/indicators/roadmap-signals";
import type { RoadmapIndicator } from "@/lib/api/indicators/roadmap-signals";
import { SortIndicator, SortOrder } from "@/lib/api/proto";
import { Indicator } from "@/lib/api/unloads";
import { getSortedYearsDesc } from "@/lib/indicator-filters";
import { buildIndicatorSearchOptions } from "@/lib/indicator-route-state";
import { m } from "@/paraglide/messages.js";

const PAGE_SIZE = 20;
const indicatorSchema = z.enum(ROADMAP_INDICATORS);

const INDICATORS: Record<
  RoadmapIndicator,
  {
    label: () => string;
    unload: Indicator;
    sortIndicator: SortIndicator;
    hasTru: boolean;
  }
> = {
  direct_award_concentration: {
    label: m.suspicious_contracts_factor_direct_award_concentration,
    unload: Indicator.DIRECT_AWARD_CONCENTRATION,
    sortIndicator: SortIndicator.DIRECT_AWARD_CONCENTRATION,
    hasTru: true,
  },
  repeated_need: {
    label: m.suspicious_contracts_factor_repeated_need,
    unload: Indicator.REPEATED_NEED,
    sortIndicator: SortIndicator.REPEATED_NEED,
    hasTru: true,
  },
  multi_supplier_fragmentation: {
    label: m.suspicious_contracts_factor_multi_supplier_fragmentation,
    unload: Indicator.MULTI_SUPPLIER_FRAGMENTATION,
    sortIndicator: SortIndicator.MULTI_SUPPLIER_FRAGMENTATION,
    hasTru: true,
  },
  payment_without_act: {
    label: m.suspicious_contracts_factor_payment_without_act,
    unload: Indicator.PAYMENT_WITHOUT_ACT,
    sortIndicator: SortIndicator.PAYMENT_WITHOUT_ACT,
    hasTru: true,
  },
  shared_supplier_contacts: {
    label: m.suspicious_contracts_factor_shared_supplier_contacts,
    unload: Indicator.SHARED_SUPPLIER_CONTACTS,
    sortIndicator: SortIndicator.SHARED_SUPPLIER_CONTACTS,
    hasTru: false,
  },
  anomalous_prepayment: {
    label: m.suspicious_contracts_factor_anomalous_prepayment,
    unload: Indicator.ANOMALOUS_PREPAYMENT,
    sortIndicator: SortIndicator.ANOMALOUS_PREPAYMENT,
    hasTru: true,
  },
};

export const Route = createFileRoute("/_auth/indicators/roadmap-signals")({
  validateSearch: z.object({
    indicator: indicatorSchema.optional().catch(undefined),
    page: z.number().optional().catch(undefined),
    searchText: z.coerce.string().optional(),
    searchVariant: z.enum(["id", "customer", "supplier"]).optional(),
    year: z.number().optional().catch(undefined),
    region: z.number().optional().catch(undefined),
    truCode: z.coerce.string().optional(),
    sort: z.string().optional(),
  }),
  component: RoadmapSignalsPage,
});

function RoadmapSignalsPage() {
  const navigate = useNavigate({ from: Route.fullPath });
  const {
    indicator = ROADMAP_INDICATORS[0],
    page = 1,
    searchText = "",
    searchVariant = "customer",
    year,
    region,
    truCode = "",
    sort = "",
  } = Route.useSearch();
  const selectedIndicator = indicatorSchema.parse(indicator);
  const indicatorConfig = INDICATORS[selectedIndicator];
  type RouteSearch = ReturnType<typeof Route.useSearch>;
  const update = (updates: Partial<RouteSearch>, resetPage = true) =>
    void navigate({
      search: (previous: RouteSearch) => ({
        ...previous,
        ...updates,
        ...(resetPage ? { page: undefined } : {}),
      }),
    });
  const filterOptions = useRiskIndicatorFilterOptions(
    indicatorConfig.sortIndicator,
  );
  const years = getSortedYearsDesc(filterOptions.data?.options?.years);
  const regions = filterOptions.data?.options?.regions ?? [];
  const [sortField, sortDirection] = sort.split("::");
  const query = useRoadmapSignals({
    indicator: selectedIndicator,
    pagination: { page, limit: PAGE_SIZE },
    commonFilters: {
      years: year ? [year] : [],
      regions: region ? [region] : [],
      search: buildIndicatorSearchOptions(searchText, searchVariant),
    },
    sortField: sortField || undefined,
    sortOrder: sortField
      ? sortDirection === "ASC"
        ? SortOrder.ASC
        : SortOrder.DESC
      : undefined,
    truCode: truCode || undefined,
  });

  return (
    <IndicatorLayout
      label={m.indicator_roadmap_signals()}
      description={m.roadmap_signals_description()}
      totalCount={query.data?.page?.totalCount}
      searchVariant={searchVariant}
      searchText={searchText}
      onSearchVariantChange={(value) => update({ searchVariant: value })}
      onSearchTextChange={(value) => update({ searchText: value || undefined })}
      years={years}
      year={year}
      allowAllYears
      onYearChange={(value) => update({ year: value })}
      regions={regions.length > 1 ? regions : []}
      region={region}
      onRegionChange={(value) => update({ region: value })}
      page={page}
      totalPages={query.data?.page?.totalPages ?? 1}
      onPageChange={(value) => update({ page: value }, false)}
      isLoading={query.isLoading || filterOptions.isPending}
      isFetching={query.isFetching}
      isError={query.isError || filterOptions.isError}
      onRetry={() => {
        if (query.isError) void query.refetch();
        if (filterOptions.isError) void filterOptions.refetch();
      }}
      unloadIndicator={indicatorConfig.unload}
      unloadRequest={{ truCode: truCode || undefined }}
      sort={sort}
      filters={
        indicatorConfig.hasTru ? (
          <FilterField label={m.roadmap_signals_tru_filter()}>
            <Input
              className="w-44"
              value={truCode}
              placeholder={m.risk_indicator_tru_code_placeholder()}
              onChange={(event) =>
                update({ truCode: event.target.value || undefined })
              }
            />
          </FilterField>
        ) : null
      }
      filterRows={
        <Tabs
          value={selectedIndicator}
          onValueChange={(value) =>
            update({
              indicator: value as RoadmapIndicator,
              sort: undefined,
              year: undefined,
              truCode: undefined,
            })
          }
          className="max-w-full min-w-0"
        >
          <div className="max-w-full overflow-x-auto pb-1">
            <TabsList variant="line">
              {ROADMAP_INDICATORS.map((value) => (
                <TabsTrigger key={value} value={value}>
                  {INDICATORS[value].label()}
                </TabsTrigger>
              ))}
            </TabsList>
          </div>
        </Tabs>
      }
    >
      <RoadmapSignalsTable
        items={query.data?.signals ?? []}
        indicator={selectedIndicator}
        year={year}
        region={region}
        sort={sort}
        onSortChange={(value) => update({ sort: value || undefined })}
      />
    </IndicatorLayout>
  );
}
