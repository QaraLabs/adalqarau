import { useEffect, useMemo, useRef, useState } from "react";
import { LoadingRows } from "@/components/data-state";
import {
  useCompanyIndicators,
  useCompanyIndicatorsSummary,
} from "@/lib/api/company-indicators";
import { SortIndicator, SortOrder } from "@/lib/api/proto";
import { useSuspiciousContracts } from "@/lib/api/suspicious-contracts";
import { getLatestAvailableYear } from "@/lib/indicator-filters";
import { getLocale } from "@/paraglide/runtime.js";
import { CompanyIndicatorAppearances } from "./-company-indicator-appearances";
import {
  CompanyIndicatorHeader,
  CompanySummaryCards,
  useCompanySummaryCards,
} from "./-company-indicator-summary";
import { CompanyQueryError } from "./-company-query-error";
import {
  CARD_KEY_TO_SORT_INDICATOR,
  DEFAULT_COMPANY_YEAR,
  YEARS,
} from "./-company-search.config";
import { mergeCompanySuspiciousContracts } from "./-company-search.model";
import { CompanySuspiciousContracts } from "./-company-suspicious-contracts";

export function CompanyIndicatorsTab({ initialBin }: { initialBin: string }) {
  const locale = getLocale();
  const [bin, setBin] = useState(initialBin);
  const [page, setPage] = useState(1);
  const [year, setYear] = useState(DEFAULT_COMPANY_YEAR);
  const [selectedCardKey, setSelectedCardKey] = useState<string | null>(null);
  const debounceRef = useRef<ReturnType<typeof setTimeout> | null>(null);
  const [debouncedBin, setDebouncedBin] = useState(initialBin);

  useEffect(() => {
    setBin(initialBin);
    setDebouncedBin(initialBin);
    setPage(1);
    setSelectedCardKey(null);
  }, [initialBin]);

  function handleBinChange(value: string) {
    setBin(value);
    if (debounceRef.current) clearTimeout(debounceRef.current);
    debounceRef.current = setTimeout(() => {
      setDebouncedBin(value.trim());
      setPage(1);
      setSelectedCardKey(null);
    }, 500);
  }

  const isBinValid = /^\d{12}$/.test(debouncedBin);
  const hasInput = bin.trim().length > 0;
  const selectedIndicatorType = selectedCardKey
    ? CARD_KEY_TO_SORT_INDICATOR[selectedCardKey]
    : undefined;
  const selectedYear =
    year ?? getLatestAvailableYear(YEARS) ?? DEFAULT_COMPANY_YEAR;
  const request =
    isBinValid && selectedYear
      ? {
          bin: debouncedBin,
          page,
          year: selectedYear,
          indicatorType: selectedIndicatorType,
        }
      : null;
  const summaryRequest =
    isBinValid && selectedYear
      ? { bin: debouncedBin, year: selectedYear }
      : null;
  const { data, isFetching, isPending, isError, refetch } =
    useCompanyIndicators(request);
  const {
    data: summaryData,
    isPending: summaryPending,
    isError: summaryError,
    isFetching: summaryFetching,
    refetch: refetchSummary,
  } = useCompanyIndicatorsSummary(summaryRequest);

  const customerQuery = useSuspiciousContracts(
    isBinValid
      ? {
          pagination: { page: 1, limit: 50 },
          commonFilters: { search: { customerBin: debouncedBin } },
          sort: {
            sortField: "lastUpdateDate",
            indicator: SortIndicator.ALL,
            sortOrder: SortOrder.DESC,
          },
        }
      : null,
  );
  const supplierQuery = useSuspiciousContracts(
    isBinValid
      ? {
          pagination: { page: 1, limit: 50 },
          commonFilters: { search: { supplierBin: debouncedBin } },
          sort: {
            sortField: "lastUpdateDate",
            indicator: SortIndicator.ALL,
            sortOrder: SortOrder.DESC,
          },
        }
      : null,
  );
  const suspiciousCustomer = customerQuery.data;
  const suspiciousSupplier = supplierQuery.data;
  const suspiciousError = customerQuery.isError || supplierQuery.isError;
  const suspiciousPending = customerQuery.isPending || supplierQuery.isPending;
  const suspiciousContracts = useMemo(
    () =>
      isBinValid
        ? mergeCompanySuspiciousContracts(
            suspiciousCustomer?.items ?? [],
            suspiciousSupplier?.items ?? [],
          )
        : [],
    [isBinValid, suspiciousCustomer, suspiciousSupplier],
  );
  const suspiciousTotal =
    suspiciousCustomer && suspiciousSupplier
      ? Number(suspiciousCustomer.meta?.total ?? 0) +
        Number(suspiciousSupplier.meta?.total ?? 0)
      : undefined;
  const summaryCards = useCompanySummaryCards(
    summaryData?.summary,
    selectedYear,
  );
  const selectedCardLabel = selectedCardKey
    ? summaryCards.find((card) => card.key === selectedCardKey)?.label
    : null;

  function selectCard(key: string | null) {
    setSelectedCardKey(key);
    setPage(1);
  }

  return (
    <div className="space-y-6">
      {isBinValid && summaryError && (
        <CompanyQueryError
          onRetry={() => void refetchSummary()}
          isFetching={summaryFetching}
        />
      )}
      {isBinValid && (
        <CompanyIndicatorHeader
          locale={locale}
          summaryData={summaryData}
          summaryLoading={summaryPending}
          suspiciousTotal={suspiciousTotal}
          bin={debouncedBin}
          selectedYear={selectedYear}
        />
      )}

      {isBinValid && (summaryData || summaryPending) && (
        <CompanySummaryCards
          cards={summaryCards}
          loading={summaryPending}
          selectedYear={selectedYear}
          selectedCardKey={selectedCardKey}
          onSelect={selectCard}
          locale={locale}
        />
      )}

      <CompanyIndicatorAppearances
        locale={locale}
        bin={bin}
        onBinChange={handleBinChange}
        hasInput={hasInput}
        isBinValid={isBinValid}
        debouncedBin={debouncedBin}
        selectedYear={selectedYear}
        onYearChange={(value) => {
          setYear(value);
          setPage(1);
        }}
        selectedCardLabel={selectedCardLabel ?? null}
        clearSelectedCard={() => selectCard(null)}
        appearances={data?.appearances ?? []}
        isFetching={isFetching}
        isLoading={isPending}
        isError={isError}
        onRetry={() => void refetch()}
        page={page}
        totalPages={data?.page?.totalPages ?? 0}
        setPage={setPage}
      />

      {isBinValid && suspiciousError && (
        <CompanyQueryError
          onRetry={() => {
            if (customerQuery.isError) void customerQuery.refetch();
            if (supplierQuery.isError) void supplierQuery.refetch();
          }}
          isFetching={customerQuery.isFetching || supplierQuery.isFetching}
        />
      )}
      {isBinValid && suspiciousPending && !suspiciousError && <LoadingRows />}
      {isBinValid && !suspiciousPending && suspiciousTotal !== undefined && (
        <CompanySuspiciousContracts
          locale={locale}
          total={suspiciousTotal}
          contracts={suspiciousContracts}
        />
      )}
    </div>
  );
}
