import type { CompanyWithIndicators } from "@proto/company_indicators/v1/company_indicators_pb";
import { IndicatorCode } from "@/components/indicators/indicator-code";
import { Button } from "@/components/ui/button";
import { DataTable } from "@/components/ui/data-table";
import { Skeleton } from "@/components/ui/skeleton";
import { useIndicatorLabels } from "@/lib/bindings";
import { formatNumber } from "@/lib/formatters";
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
  /** BINs of the open rows, so a new page or sort does not open others. */
  expandedRows: Set<string>;
  setExpandedRows: React.Dispatch<React.SetStateAction<Set<string>>>;
  queryEnabled: boolean;
  hasInput: boolean;
  isQueryValid: boolean;
  isPending: boolean;
  isError: boolean;
  isFetching: boolean;
  onRetry: () => void;
  onOpenIndicators: (bin: string) => void;
};

function companyBin(company: CompanyWithIndicators) {
  return company.company?.bin ?? "";
}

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

  function toggleRow(bin: string) {
    setExpandedRows((previous) => {
      const next = new Set(previous);
      if (next.has(bin)) next.delete(bin);
      else next.add(bin);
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
            cn(
              "cursor-pointer",
              expandedRows.has(companyBin(row.original)) && "bg-muted/40",
            )
          }
          onRowClick={(row) => toggleRow(companyBin(row.original))}
          getRowAriaLabel={(row) =>
            `${copy.indicatorDetails}: ${row.original.company?.name || row.original.company?.bin || copy.company}`
          }
          getRowAriaExpanded={(row) =>
            expandedRows.has(companyBin(row.original))
          }
          renderSubRow={(row) => {
            if (!expandedRows.has(companyBin(row.original))) return null;
            return (
              <div className="grid gap-2 bg-muted/20 p-4 sm:grid-cols-2 xl:grid-cols-3">
                {indicatorConfig
                  .filter((config) => enabled.has(config.key))
                  .map((config) => {
                    const count = Number(
                      row.original.indicatorCounts?.[
                        config.key as keyof typeof row.original.indicatorCounts
                      ] ?? 0,
                    );
                    return (
                      <div
                        key={config.key}
                        className="flex min-w-0 items-center gap-3 rounded-md border bg-background px-3 py-2"
                      >
                        <IndicatorCode code={config.code} />
                        <span className="line-clamp-2 min-w-0 flex-1 text-sm leading-5">
                          {indicatorLabels[config.labelKey]}
                        </span>
                        <span
                          className={cn(
                            "shrink-0 text-base font-semibold tabular-nums",
                            count === 0 && "font-normal text-muted-foreground",
                          )}
                        >
                          {formatNumber(count)}
                        </span>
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
