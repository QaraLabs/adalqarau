import type { CompanyWithIndicators } from "@proto/company_indicators/v1/company_indicators_pb";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { DataTable } from "@/components/ui/data-table";
import { Skeleton } from "@/components/ui/skeleton";
import { useIndicatorLabels } from "@/lib/bindings";
import { cn } from "@/lib/utils";
import type {
  CompanySearchIndicatorConfig,
  IndicatorKey,
} from "./-company-search.config";
import { CompanyQueryError } from "./-company-query-error";
import { useCompanySearchColumns } from "./-company-search-list-columns";
import { CompanySearchEmptyState } from "./-company-search-list-filters";
import { COMPANY_SEARCH_COPY } from "./-company-search.config";

type PageInfo = { totalPages: number } | undefined;

type CompanySearchResultsProps = {
  indicatorConfig: readonly CompanySearchIndicatorConfig[];
  locale: keyof typeof COMPANY_SEARCH_COPY;
  companies: CompanyWithIndicators[];
  pageInfo: PageInfo;
  page: number;
  onPageChange: (page: number) => void;
  enabled: Set<IndicatorKey>;
  expandedRows: Set<number>;
  setExpandedRows: React.Dispatch<React.SetStateAction<Set<number>>>;
  queryEnabled: boolean;
  hasInput: boolean;
  isQueryValid: boolean;
  isPending: boolean;
  isError: boolean;
  isFetching: boolean;
  onRetry: () => void;
  onOpenIndicators: (bin: string) => void;
};

export function CompanySearchResults({
  indicatorConfig,
  locale,
  companies,
  pageInfo,
  page,
  onPageChange,
  enabled,
  expandedRows,
  setExpandedRows,
  queryEnabled,
  hasInput,
  isQueryValid,
  isPending,
  isError,
  isFetching,
  onRetry,
  onOpenIndicators,
}: CompanySearchResultsProps) {
  const copy = COMPANY_SEARCH_COPY[locale];
  const indicatorLabels = useIndicatorLabels();

  function toggleRow(index: number) {
    setExpandedRows((previous) => {
      const next = new Set(previous);
      if (next.has(index)) next.delete(index);
      else next.add(index);
      return next;
    });
  }

  const columns = useCompanySearchColumns({
    locale,
    expandedRows,
    toggleRow,
    onOpenIndicators,
  });

  return (
    <>
      {queryEnabled && isError && (
        <CompanyQueryError onRetry={onRetry} isFetching={isFetching} />
      )}
      {!queryEnabled && enabled.size === 0 ? (
        <CompanySearchEmptyState message={copy.selectIndicator} />
      ) : hasInput && !isQueryValid ? (
        <CompanySearchEmptyState message={copy.minTwoCharsSearch} />
      ) : queryEnabled && isPending ? (
        <div className="flex flex-col gap-2">
          {Array.from({ length: 5 }).map((_, index) => (
            <Skeleton key={index} className="h-12 w-full" />
          ))}
        </div>
      ) : isError && companies.length === 0 ? null : (
        <DataTable
          columns={columns}
          data={companies}
          getRowId={(company, index) =>
            `${company.company?.bin ?? "company"}-${index}`
          }
          emptyMessage={copy.companiesNotFound}
          className="min-w-0 [&_table]:table-fixed"
          getRowClassName={(row) =>
            cn("cursor-pointer", expandedRows.has(row.index) && "bg-muted/40")
          }
          onRowClick={(row) => toggleRow(row.index)}
          getRowAriaLabel={(row) =>
            `${copy.indicatorDetails}: ${row.original.company?.name || row.original.company?.bin || copy.company}`
          }
          getRowAriaExpanded={(row) => expandedRows.has(row.index)}
          renderSubRow={(row) => {
            if (!expandedRows.has(row.index)) return null;
            return (
              <div className="grid grid-cols-2 gap-2 bg-muted/20 p-4 sm:grid-cols-4">
                {indicatorConfig
                  .filter((config) => enabled.has(config.key))
                  .map((config) => {
                    const label = indicatorLabels[config.labelKey];
                    const count =
                      row.original.indicatorCounts?.[
                        config.key as keyof typeof row.original.indicatorCounts
                      ] ?? 0;
                    const numericCount = Number(count);
                    return (
                      <div
                        key={config.key}
                        className="flex items-center gap-3 rounded-lg border bg-background px-3 py-2"
                      >
                        <div className="flex size-8 shrink-0 items-center justify-center rounded-md bg-muted text-muted-foreground">
                          <config.icon />
                        </div>
                        <div className="min-w-0 flex-1">
                          <p className="truncate text-sm font-medium">
                            {label}
                          </p>
                        </div>
                        <Badge
                          variant={numericCount > 0 ? "default" : "secondary"}
                        >
                          {numericCount}
                        </Badge>
                      </div>
                    );
                  })}
              </div>
            );
          }}
        />
      )}

      {(pageInfo?.totalPages ?? 0) > 1 && (
        <div className="flex items-center justify-center gap-2 pt-1">
          <Button
            variant="outline"
            size="sm"
            disabled={page <= 1}
            onClick={() => onPageChange(page - 1)}
          >
            {copy.previous}
          </Button>
          <span className="text-sm text-muted-foreground">
            {page} / {pageInfo?.totalPages ?? 1}
          </span>
          <Button
            variant="outline"
            size="sm"
            disabled={page >= (pageInfo?.totalPages ?? 1)}
            onClick={() => onPageChange(page + 1)}
          >
            {copy.next}
          </Button>
        </div>
      )}
    </>
  );
}
