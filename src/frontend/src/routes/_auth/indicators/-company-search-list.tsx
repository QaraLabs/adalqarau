import { useEffect, useMemo, useRef, useState } from "react";
import {
  CompanySearchSort,
  useSearchCompanies,
} from "@/lib/api/company-indicators";
import { getLocale } from "@/paraglide/runtime.js";
import type {
  CompanySearchIndicatorConfig,
  IndicatorKey,
} from "./-company-search.config";
import { CompanySearchFilters } from "./-company-search-list-filters";
import { CompanySearchResults } from "./-company-search-list-results";
import { COMPANY_SEARCH_COPY } from "./-company-search.config";

export function CompanySearchTab({
  indicatorConfig,
  onOpenIndicators,
  initialQuery,
  page,
  sort,
  enabled,
  minimumSignals,
  onQueryChange,
  onPageChange,
  onSortChange,
  onEnabledChange,
  onMinimumSignalsChange,
}: {
  indicatorConfig: readonly CompanySearchIndicatorConfig[];
  onOpenIndicators: (bin: string) => void;
  initialQuery?: string;
  page: number;
  sort?: number;
  enabled: Set<IndicatorKey>;
  minimumSignals?: number;
  onQueryChange: (query: string) => void;
  onPageChange: (page: number) => void;
  onSortChange: (sort: CompanySearchSort) => void;
  onEnabledChange: (enabled: Set<IndicatorKey>) => void;
  onMinimumSignalsChange: (value: number | undefined) => void;
}) {
  const locale = getLocale();
  const copy = COMPANY_SEARCH_COPY[locale];
  const [query, setQuery] = useState(initialQuery ?? "");
  const sortBy =
    sort === CompanySearchSort.RISK_SCORE
      ? CompanySearchSort.RISK_SCORE
      : CompanySearchSort.TOTAL_INDICATORS;
  const [expandedRows, setExpandedRows] = useState<Set<number>>(new Set());
  const debounceRef = useRef<ReturnType<typeof setTimeout> | null>(null);
  const [debouncedQuery, setDebouncedQuery] = useState(
    initialQuery?.trim() ?? "",
  );

  useEffect(
    () => () => {
      if (debounceRef.current) clearTimeout(debounceRef.current);
    },
    [],
  );

  function handleQueryChange(value: string) {
    setQuery(value);
    if (debounceRef.current) clearTimeout(debounceRef.current);
    debounceRef.current = setTimeout(() => {
      setDebouncedQuery(value.trim());
      onQueryChange(value.trim());
    }, 500);
  }

  const isQueryValid =
    debouncedQuery.length === 0 || debouncedQuery.length >= 2;
  const hasInput = query.trim().length > 0;
  const indicators = useMemo(
    () =>
      indicatorConfig
        .filter((config) => enabled.has(config.key))
        .map((config) => config.sortIndicator),
    [enabled, indicatorConfig],
  );
  const queryEnabled = isQueryValid && enabled.size > 0;
  const { data, isFetching, isPending, isError, refetch } = useSearchCompanies(
    queryEnabled
      ? {
          query: debouncedQuery,
          page,
          indicators,
          minimumSignalCount: minimumSignals,
          sortBy,
        }
      : { query: "\0", page: 1 },
  );
  const companies = data?.companies ?? [];
  const pageInfo = data?.page;

  return (
    <div className="flex flex-col gap-5">
      <div className="flex flex-col gap-4 lg:flex-row lg:items-start lg:justify-between">
        <div className="flex items-start">
          <div className="flex flex-col gap-1">
            <h3 className="text-lg font-semibold tracking-tight">
              {copy.topCompaniesTitle}
            </h3>
            <p className="text-sm leading-6 text-muted-foreground">
              {copy.topCompaniesDescription}
            </p>
          </div>
        </div>
        <div className="grid grid-cols-3 gap-2 text-center">
          <div className="rounded-lg border bg-background px-3 py-2">
            <p className="text-sm font-semibold">{companies.length || "—"}</p>
            <p className="text-[11px] text-muted-foreground">
              {copy.inResults}
            </p>
          </div>
          <div className="rounded-lg border bg-background px-3 py-2">
            <p className="text-sm font-semibold">{enabled.size}</p>
            <p className="text-[11px] text-muted-foreground">{copy.active}</p>
          </div>
          <div className="rounded-lg border bg-background px-3 py-2">
            <p className="text-sm font-semibold">{pageInfo?.totalPages ?? 1}</p>
            <p className="text-[11px] text-muted-foreground">{copy.pages}</p>
          </div>
        </div>
      </div>

      <CompanySearchFilters
        indicatorConfig={indicatorConfig}
        locale={locale}
        enabled={enabled}
        minimumSignals={minimumSignals}
        onEnabledChange={onEnabledChange}
        onMinimumSignalsChange={onMinimumSignalsChange}
        query={query}
        onQueryChange={handleQueryChange}
        sortBy={sortBy}
        onSortChange={(value) => {
          onSortChange(value);
        }}
        isFetching={isFetching}
        isPending={isPending}
        hasInput={hasInput}
        isQueryValid={isQueryValid}
      />

      <div className="flex flex-col gap-3">
        <CompanySearchResults
          indicatorConfig={indicatorConfig}
          locale={locale}
          companies={companies}
          pageInfo={pageInfo}
          page={page}
          onPageChange={onPageChange}
          enabled={enabled}
          expandedRows={expandedRows}
          setExpandedRows={setExpandedRows}
          queryEnabled={queryEnabled}
          hasInput={hasInput}
          isQueryValid={isQueryValid}
          isPending={isPending}
          isError={isError}
          isFetching={isFetching}
          onRetry={() => void refetch()}
          onOpenIndicators={onOpenIndicators}
        />
      </div>
    </div>
  );
}
