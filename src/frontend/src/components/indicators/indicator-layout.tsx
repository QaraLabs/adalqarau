import type { ReactNode } from "react";
import { Link } from "@tanstack/react-router";
import { BookOpen, ChevronLeft, ChevronRight } from "lucide-react";
import { useEffect, useRef, useState } from "react";
import { LoadingRows, RetryableErrorState } from "@/components/data-state";
import { ActiveFilters, FilterField } from "@/components/filter-layout";
import { Page } from "@/components/page-shell";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select";
import { Skeleton } from "@/components/ui/skeleton";
import type { UnloadRequestInput } from "@/lib/api/unloads";
import { useAuth } from "@/lib/auth-context";
import { getEffectiveUserRegions, useRegionLabels } from "@/lib/bindings";
import { formatMonthName } from "@/lib/formatters";
import type { IndicatorSlug } from "@/lib/indicator-evidence";
import { getIndicatorRule } from "@/lib/indicator-evidence";
import { localizedTradeMethodName } from "@/lib/localized-domain";
import { buildSortCriteria } from "@/lib/sort";
import { cn } from "@/lib/utils";
import { m } from "@/paraglide/messages.js";
import { getLocale } from "@/paraglide/runtime.js";
import { CreateUnloadButton } from "./create-unload-button";
import { IndicatorFiltersPanel } from "./indicator-filters-panel";

type SearchVariant = "id" | "customer" | "supplier";
type IndicatorYear = number | "all";

interface IndicatorLayoutProps {
  /** Catalog key of the indicator; selects the rule summary and FAQ anchor. */
  indicator: IndicatorSlug;
  label: string;
  title?: ReactNode;
  description?: ReactNode;
  totalCount?: number | bigint;
  searchVariant: SearchVariant;
  searchText: string;
  onSearchVariantChange: (v: SearchVariant) => void;
  onSearchTextChange: (v: string) => void;
  years?: number[];
  year?: IndicatorYear;
  allowAllYears?: boolean;
  onYearChange?: (v: IndicatorYear) => void;
  months?: number[];
  month?: number;
  onMonthChange?: (v: number | undefined) => void;
  regions?: number[];
  region?: number;
  onRegionChange?: (v: number | undefined) => void;
  tradeMethods?: string[];
  tradeMethod?: string;
  onTradeMethodChange?: (v: string | undefined) => void;
  page: number;
  totalPages: number;
  onPageChange: (p: number) => void;
  isLoading: boolean;
  isFetching?: boolean;
  isError?: boolean;
  onRetry?: () => void;
  filters?: ReactNode;
  filterRows?: ReactNode;
  unloadIndicator?: number;
  sort?: string;
  unloadRequest?: UnloadRequestInput;
  className?: string;
  contentClassName?: string;
  children: ReactNode;
}

interface IndicatorLayoutRootProps {
  className?: string;
  children: ReactNode;
}

interface IndicatorHeaderProps {
  indicator?: IndicatorSlug;
  title?: ReactNode;
  description?: ReactNode;
  totalCount?: number | bigint;
  action?: ReactNode;
}

interface IndicatorSearchControlsProps {
  searchVariant: SearchVariant;
  searchText: string;
  onSearchVariantChange: (v: SearchVariant) => void;
  onSearchTextChange: (v: string) => void;
  onPageReset?: () => void;
}

interface IndicatorYearFilterProps {
  years?: number[];
  year?: IndicatorYear;
  allowAllYears?: boolean;
  onYearChange?: (v: IndicatorYear) => void;
  isLoading?: boolean;
  onPageReset?: () => void;
}

interface IndicatorFiltersProps {
  children: ReactNode;
}

interface IndicatorContentProps {
  isLoading: boolean;
  isFetching?: boolean;
  isError?: boolean;
  onRetry?: () => void;
  className?: string;
  children: ReactNode;
}

interface IndicatorPaginationProps {
  page: number;
  totalPages: number;
  totalCount?: number | bigint;
  onPageChange: (p: number) => void;
}

const searchPlaceholderByVariant = {
  customer: m.indicator_layout_search_placeholder_customer,
  supplier: m.indicator_layout_search_placeholder_supplier,
  id: m.indicator_layout_search_placeholder_id,
} as const;

function IndicatorLayoutRoot({
  className,
  children,
}: IndicatorLayoutRootProps) {
  return <Page className={className}>{children}</Page>;
}

function IndicatorRuleSummary({ indicator }: { indicator: IndicatorSlug }) {
  return (
    <span className="flex max-w-4xl flex-col gap-1">
      <span className="text-sm leading-6">
        {getIndicatorRule(indicator, getLocale())}
      </span>
      <span className="flex flex-wrap items-center gap-x-3 gap-y-1 text-xs">
        <span>{m.indicator_layout_signal_note()}</span>
        <Link
          to="/faq"
          hash={indicator}
          className="inline-flex items-center gap-1 rounded-sm font-medium text-foreground underline-offset-4 hover:underline focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none"
        >
          <BookOpen aria-hidden="true" className="size-3.5 shrink-0" />
          {m.indicator_layout_rule_link()}
        </Link>
      </span>
    </span>
  );
}

function IndicatorHeader({
  indicator,
  title,
  description,
  totalCount,
  action,
}: IndicatorHeaderProps) {
  return (
    <Page.Header className="xl:flex-row">
      <div className="flex min-w-0 flex-col gap-2">
        {title ? <Page.Heading>{title}</Page.Heading> : null}
        <Page.Description>
          <span className="flex flex-col items-start gap-2">
            {indicator ? <IndicatorRuleSummary indicator={indicator} /> : null}
            {description ? (
              <span className="max-w-4xl text-sm leading-6">{description}</span>
            ) : null}
            <span className="flex flex-wrap items-center gap-2">
              {totalCount != null ? (
                <Badge variant="secondary">
                  {totalCount.toString()} {m.indicator_layout_records()}
                </Badge>
              ) : (
                <Skeleton className="h-5 w-28 shrink-0" />
              )}
            </span>
          </span>
        </Page.Description>
      </div>
      {action}
    </Page.Header>
  );
}

function IndicatorSearchControls({
  searchVariant,
  searchText,
  onSearchVariantChange,
  onSearchTextChange,
  onPageReset,
}: IndicatorSearchControlsProps) {
  const [draftSearchText, setDraftSearchText] = useState(searchText);
  const onSearchTextChangeRef = useRef(onSearchTextChange);
  const onPageResetRef = useRef(onPageReset);

  useEffect(() => {
    onSearchTextChangeRef.current = onSearchTextChange;
    onPageResetRef.current = onPageReset;
  }, [onPageReset, onSearchTextChange]);

  useEffect(() => {
    setDraftSearchText(searchText);
  }, [searchText]);

  useEffect(() => {
    if (draftSearchText === searchText) return;
    const timeout = window.setTimeout(() => {
      onSearchTextChangeRef.current(draftSearchText);
      onPageResetRef.current?.();
    }, 300);
    return () => window.clearTimeout(timeout);
  }, [draftSearchText, searchText]);

  return (
    <>
      <FilterField
        label={m.indicator_layout_search_by()}
        className="min-w-36 flex-1 md:max-w-40"
      >
        <Select
          value={searchVariant}
          onValueChange={(value: SearchVariant) => {
            onSearchVariantChange(value);
            onPageReset?.();
          }}
        >
          <SelectTrigger className="w-full">
            <SelectValue />
          </SelectTrigger>
          <SelectContent>
            <SelectItem value="customer">
              {m.indicator_layout_customer_field()}
            </SelectItem>
            <SelectItem value="supplier">
              {m.indicator_layout_supplier_field()}
            </SelectItem>
            <SelectItem value="id">{m.indicator_layout_id_field()}</SelectItem>
          </SelectContent>
        </Select>
      </FilterField>

      <FilterField
        label={m.indicator_layout_search_value()}
        className="relative min-w-48 flex-[1.4] lg:max-w-[34rem]"
      >
        <Input
          placeholder={searchPlaceholderByVariant[searchVariant]()}
          value={draftSearchText}
          onChange={(event) => setDraftSearchText(event.target.value)}
        />
      </FilterField>
    </>
  );
}

function IndicatorYearFilter({
  years,
  year,
  allowAllYears = false,
  onYearChange,
  isLoading = false,
  onPageReset,
}: IndicatorYearFilterProps) {
  if (!onYearChange || (!isLoading && (!years || years.length === 0))) {
    return null;
  }

  return (
    <FilterField
      label={m.indicator_layout_year()}
      className="min-w-32 flex-1 md:max-w-36"
    >
      <Select
        value={year?.toString() ?? ""}
        disabled={isLoading}
        onValueChange={(value) => {
          onYearChange(value === "all" ? "all" : Number(value));
          onPageReset?.();
        }}
      >
        <SelectTrigger className="w-full">
          <SelectValue placeholder={m.indicator_layout_year()} />
        </SelectTrigger>
        <SelectContent>
          {allowAllYears ? (
            <SelectItem value="all">
              {m.indicator_layout_all_years()}
            </SelectItem>
          ) : null}
          {(years ?? []).map((currentYear) => (
            <SelectItem key={currentYear} value={currentYear.toString()}>
              {currentYear}
            </SelectItem>
          ))}
        </SelectContent>
      </Select>
    </FilterField>
  );
}

function IndicatorFilters({ children }: IndicatorFiltersProps) {
  return (
    <IndicatorFiltersPanel>
      <div className="flex flex-col gap-4">{children}</div>
    </IndicatorFiltersPanel>
  );
}

function IndicatorContent({
  isLoading,
  isFetching = false,
  isError = false,
  onRetry,
  className,
  children,
}: IndicatorContentProps) {
  return (
    <div className={cn("relative max-w-full min-w-0", className)}>
      {isFetching && !isLoading ? (
        <div className="absolute inset-x-0 top-0 z-10 h-0.5 overflow-hidden bg-muted">
          <div className="h-full w-1/3 animate-pulse bg-primary" />
        </div>
      ) : null}
      {isLoading ? (
        <LoadingRows />
      ) : isError ? (
        <RetryableErrorState
          title={m.contract_history_error()}
          onRetry={onRetry}
        />
      ) : (
        <div
          className={cn(
            "transition-opacity",
            isFetching ? "opacity-60" : "opacity-100",
          )}
        >
          {children}
        </div>
      )}
    </div>
  );
}

function IndicatorPagination({
  page,
  totalPages,
  totalCount,
  onPageChange,
}: IndicatorPaginationProps) {
  if (totalPages <= 1) {
    return null;
  }

  return (
    <div className="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
      <p className="text-xs text-muted-foreground">
        {m.indicator_layout_page({ page, totalPages })}
        {totalCount != null
          ? ` · ${totalCount.toString()} ${m.indicator_layout_records()}`
          : ""}
      </p>
      <div className="flex items-center gap-1">
        <Button
          variant="outline"
          size="sm"
          aria-label={m.related_contracts_previous()}
          onClick={() => onPageChange(Math.max(1, page - 1))}
          disabled={page <= 1}
        >
          <ChevronLeft data-icon="inline-start" />
        </Button>
        <Button
          variant="outline"
          size="sm"
          aria-label={m.related_contracts_next()}
          onClick={() => onPageChange(Math.min(totalPages, page + 1))}
          disabled={page >= totalPages}
        >
          <ChevronRight data-icon="inline-start" />
        </Button>
      </div>
    </div>
  );
}

export function IndicatorLayout({
  indicator,
  label,
  title = label,
  description,
  totalCount,
  searchVariant,
  searchText,
  onSearchVariantChange,
  onSearchTextChange,
  years,
  year,
  allowAllYears,
  onYearChange,
  months,
  month,
  onMonthChange,
  regions,
  region,
  onRegionChange,
  tradeMethods,
  tradeMethod,
  onTradeMethodChange,
  page,
  totalPages,
  onPageChange,
  isLoading,
  isFetching = false,
  isError = false,
  onRetry,
  filters,
  filterRows,
  unloadIndicator,
  sort,
  unloadRequest,
  className,
  contentClassName,
  children,
}: IndicatorLayoutProps) {
  const locale = getLocale();
  const resetPage = () => onPageChange(1);
  const numericYear = typeof year === "number" ? year : undefined;
  const { user } = useAuth();
  const regionLabels = useRegionLabels();
  const allowedRegions = new Set(getEffectiveUserRegions(user?.regions));
  const effectiveRegions = (regions ?? []).filter((value) =>
    allowedRegions.has(value),
  );
  const activeFilters = [
    searchText
      ? {
          id: "search",
          label: m.indicator_layout_search_value(),
          value: searchText,
          onRemove: () => onSearchTextChange(""),
        }
      : null,
    numericYear && onYearChange
      ? {
          id: "year",
          label: m.indicator_layout_year(),
          value: String(numericYear),
          onRemove: () => onYearChange("all"),
        }
      : null,
    month && onMonthChange
      ? {
          id: "month",
          label: m.risk_indicator_month(),
          value: formatMonthName(month),
          onRemove: () => onMonthChange(undefined),
        }
      : null,
    region && onRegionChange
      ? {
          id: "region",
          label: m.suspicious_contracts_region(),
          value: regionLabels[region] ?? String(region),
          onRemove: () => onRegionChange(undefined),
        }
      : null,
    tradeMethod && onTradeMethodChange
      ? {
          id: "trade-method",
          label: m.public_indicators_procurement_method(),
          value: localizedTradeMethodName(tradeMethod, undefined, locale),
          onRemove: () => onTradeMethodChange(undefined),
        }
      : null,
  ].filter((filter) => filter != null);

  return (
    <IndicatorLayoutRoot className={className}>
      <IndicatorHeader
        indicator={indicator}
        title={title}
        description={description}
        totalCount={totalCount}
        action={
          unloadIndicator != null ? (
            <CreateUnloadButton
              indicator={unloadIndicator}
              disabled={isLoading || isError}
              page={page}
              year={numericYear}
              searchText={
                searchVariant !== "customer"
                  ? searchText
                  : searchText || undefined
              }
              searchVariant={searchVariant}
              commonFilters={{
                years: numericYear ? [numericYear] : [],
                months: month ? [month] : [],
                regions: region ? [region] : [],
                tradeMethods: tradeMethod ? [tradeMethod] : [],
                search: searchText
                  ? {
                      id: searchVariant === "id" ? searchText : undefined,
                      customer:
                        searchVariant === "customer" ? searchText : undefined,
                      supplier:
                        searchVariant === "supplier" ? searchText : undefined,
                    }
                  : undefined,
              }}
              sort={
                unloadIndicator != null
                  ? buildSortCriteria(sort ?? "", unloadIndicator)
                  : undefined
              }
              request={unloadRequest}
            />
          ) : null
        }
      />

      <IndicatorFilters>
        <div className="flex flex-wrap items-end gap-3">
          <IndicatorSearchControls
            searchVariant={searchVariant}
            searchText={searchText}
            onSearchVariantChange={onSearchVariantChange}
            onSearchTextChange={onSearchTextChange}
            onPageReset={resetPage}
          />
          <IndicatorYearFilter
            years={years}
            year={year}
            allowAllYears={allowAllYears}
            onYearChange={onYearChange}
            isLoading={isLoading}
            onPageReset={resetPage}
          />
          {months?.length && onMonthChange ? (
            <FilterField
              label={m.risk_indicator_month()}
              className="min-w-32 flex-1 md:max-w-40"
            >
              <Select
                value={month?.toString() ?? "all"}
                onValueChange={(value) =>
                  onMonthChange(value === "all" ? undefined : Number(value))
                }
              >
                <SelectTrigger className="w-full">
                  <SelectValue />
                </SelectTrigger>
                <SelectContent>
                  <SelectItem value="all">—</SelectItem>
                  {months.map((value) => (
                    <SelectItem key={value} value={String(value)}>
                      {formatMonthName(value)}
                    </SelectItem>
                  ))}
                </SelectContent>
              </Select>
            </FilterField>
          ) : null}
          {effectiveRegions.length > 1 && onRegionChange ? (
            <FilterField
              label={m.suspicious_contracts_region()}
              className="min-w-40 flex-1 md:max-w-56"
            >
              <Select
                value={region?.toString() ?? "all"}
                onValueChange={(value) =>
                  onRegionChange(value === "all" ? undefined : Number(value))
                }
              >
                <SelectTrigger className="w-full">
                  <SelectValue />
                </SelectTrigger>
                <SelectContent>
                  <SelectItem value="all">—</SelectItem>
                  {effectiveRegions.map((value) => (
                    <SelectItem key={value} value={String(value)}>
                      {regionLabels[value] ?? String(value)}
                    </SelectItem>
                  ))}
                </SelectContent>
              </Select>
            </FilterField>
          ) : null}
          {tradeMethods?.length && onTradeMethodChange ? (
            <FilterField
              label={m.public_indicators_procurement_method()}
              className="min-w-48 flex-1 md:max-w-72"
            >
              <Select
                value={tradeMethod ?? "all"}
                onValueChange={(value) =>
                  onTradeMethodChange(value === "all" ? undefined : value)
                }
              >
                <SelectTrigger className="w-full">
                  <SelectValue />
                </SelectTrigger>
                <SelectContent>
                  <SelectItem value="all">—</SelectItem>
                  {tradeMethods.map((value) => (
                    <SelectItem key={value} value={value}>
                      {localizedTradeMethodName(value, undefined, locale)}
                    </SelectItem>
                  ))}
                </SelectContent>
              </Select>
            </FilterField>
          ) : null}
          {filters}
        </div>

        {filterRows ? (
          <div className="flex flex-wrap items-end gap-3">{filterRows}</div>
        ) : null}
        <ActiveFilters
          filters={activeFilters}
          appliedLabel={m.indicator_layout_applied_filters()}
          clearAllLabel={m.indicator_layout_clear_all()}
          onClearAll={() => {
            onSearchTextChange("");
            onYearChange?.("all");
            onMonthChange?.(undefined);
            onRegionChange?.(undefined);
            onTradeMethodChange?.(undefined);
          }}
        />
      </IndicatorFilters>

      <IndicatorContent
        isLoading={isLoading}
        isFetching={isFetching}
        isError={isError}
        onRetry={onRetry}
        className={contentClassName}
      >
        {children}
      </IndicatorContent>

      {isError ? null : (
        <IndicatorPagination
          page={page}
          totalPages={totalPages}
          totalCount={totalCount}
          onPageChange={onPageChange}
        />
      )}
    </IndicatorLayoutRoot>
  );
}

IndicatorLayout.Root = IndicatorLayoutRoot;
IndicatorLayout.Header = IndicatorHeader;
IndicatorLayout.Filters = IndicatorFilters;
IndicatorLayout.SearchControls = IndicatorSearchControls;
IndicatorLayout.YearFilter = IndicatorYearFilter;
IndicatorLayout.Content = IndicatorContent;
IndicatorLayout.Pagination = IndicatorPagination;
