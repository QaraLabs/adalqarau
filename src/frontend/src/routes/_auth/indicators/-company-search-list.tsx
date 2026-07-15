import { useMemo, useRef, useState } from "react";
import {
  CompanySearchSort,
  useSearchCompanies,
} from "@/lib/api/company-indicators";
import { getLocale } from "@/paraglide/runtime.js";
import type { IndicatorKey } from "./-company-search.config";
import { CompanySearchFilters } from "./-company-search-list-filters";
import { CompanySearchResults } from "./-company-search-list-results";
import {
  COMPANY_SEARCH_COPY,
  INDICATOR_CONFIG,
} from "./-company-search.config";

export function CompanySearchTab({
  onOpenIndicators,
  initialQuery,
}: {
  onOpenIndicators: (bin: string) => void;
  initialQuery?: string;
}) {
  const locale = getLocale();
  const copy = COMPANY_SEARCH_COPY[locale];
  const [query, setQuery] = useState(initialQuery ?? "");
  const [page, setPage] = useState(1);
  const [sortBy, setSortBy] = useState<CompanySearchSort>(
    CompanySearchSort.TOTAL_INDICATORS,
  );
  const [enabled, setEnabled] = useState<Set<IndicatorKey>>(
    new Set(INDICATOR_CONFIG.map((config) => config.key)),
  );
  const [expandedRows, setExpandedRows] = useState<Set<number>>(new Set());
  const debounceRef = useRef<ReturnType<typeof setTimeout> | null>(null);
  const [debouncedQuery, setDebouncedQuery] = useState(
    initialQuery?.trim() ?? "",
  );

  function handleQueryChange(value: string) {
    setQuery(value);
    if (debounceRef.current) clearTimeout(debounceRef.current);
    debounceRef.current = setTimeout(() => {
      setDebouncedQuery(value.trim());
      setPage(1);
    }, 500);
  }

  const isQueryValid =
    debouncedQuery.length === 0 || debouncedQuery.length >= 2;
  const hasInput = query.trim().length > 0;
  const excludedIndicators = useMemo(
    () =>
      INDICATOR_CONFIG.filter((config) => !enabled.has(config.key)).map(
        (config) => config.sortIndicator,
      ),
    [enabled],
  );
  const queryEnabled = isQueryValid && enabled.size > 0;
  const { data, isFetching, isPending } = useSearchCompanies(
    queryEnabled
      ? { query: debouncedQuery, page, excludedIndicators, sortBy }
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
        locale={locale}
        enabled={enabled}
        setEnabled={setEnabled}
        query={query}
        onQueryChange={handleQueryChange}
        sortBy={sortBy}
        onSortChange={(value) => {
          setSortBy(value);
          setPage(1);
        }}
        isFetching={isFetching}
        isPending={isPending}
        hasInput={hasInput}
        isQueryValid={isQueryValid}
        resetPage={() => setPage(1)}
      />

      <div className="flex flex-col gap-3">
        <CompanySearchResults
          locale={locale}
          companies={companies}
          pageInfo={pageInfo}
          page={page}
          setPage={setPage}
          enabled={enabled}
          expandedRows={expandedRows}
          setExpandedRows={setExpandedRows}
          queryEnabled={queryEnabled}
          hasInput={hasInput}
          isQueryValid={isQueryValid}
          isPending={isPending}
          onOpenIndicators={onOpenIndicators}
        />
      </div>
    </div>
  );
}
