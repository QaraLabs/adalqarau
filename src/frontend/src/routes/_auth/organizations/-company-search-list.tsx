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
  onClearFilters,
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
  onClearFilters: () => void;
}) {
  const locale = getLocale();
  const [query, setQuery] = useState(initialQuery ?? "");
  const sortBy =
    sort === CompanySearchSort.RISK_SCORE
      ? CompanySearchSort.RISK_SCORE
      : CompanySearchSort.TOTAL_INDICATORS;
  const [expandedRows, setExpandedRows] = useState<Set<string>>(new Set());
  const debounceRef = useRef<ReturnType<typeof setTimeout> | null>(null);
  const lastEmittedQueryRef = useRef<string>(initialQuery?.trim() ?? "");
  const [debouncedQuery, setDebouncedQuery] = useState(
    initialQuery?.trim() ?? "",
  );

  // Sync external URL query changes (e.g. back/forward navigation) without
  // remounting the tab and losing input focus during typing.
  useEffect(() => {
    const normalized = initialQuery?.trim() ?? "";
    if (normalized === lastEmittedQueryRef.current) {
      return;
    }
    lastEmittedQueryRef.current = normalized;
    setQuery(initialQuery ?? "");
    setDebouncedQuery(normalized);
  }, [initialQuery]);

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
      const trimmed = value.trim();
      lastEmittedQueryRef.current = trimmed;
      setDebouncedQuery(trimmed);
      onQueryChange(trimmed);
    }, 500);
  }

  // Clears the draft too: a pending pause would put the old query back.
  function handleClearFilters() {
    if (debounceRef.current) clearTimeout(debounceRef.current);
    lastEmittedQueryRef.current = "";
    setQuery("");
    setDebouncedQuery("");
    onClearFilters();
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
    {
      query: debouncedQuery,
      page,
      indicators,
      minimumSignalCount: minimumSignals,
      sortBy,
    },
    queryEnabled,
  );
  const companies = data?.companies ?? [];
  const pageInfo = data?.page;

  return (
    <div className="flex flex-col gap-5">
      <CompanySearchFilters
        indicatorConfig={indicatorConfig}
        locale={locale}
        enabled={enabled}
        minimumSignals={minimumSignals}
        onEnabledChange={onEnabledChange}
        onMinimumSignalsChange={onMinimumSignalsChange}
        onClearFilters={handleClearFilters}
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
