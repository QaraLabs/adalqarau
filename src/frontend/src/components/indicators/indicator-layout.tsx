import type { ReactNode } from "react";
import { ChevronLeft, ChevronRight } from "lucide-react";
import { LoadingRows } from "@/components/data-state";
import { FilterField } from "@/components/filter-layout";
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
import { useIndicatorStatusLabels } from "@/lib/bindings";
import { getLatestAvailableYear } from "@/lib/indicator-filters";
import { cn } from "@/lib/utils";
import { m } from "@/paraglide/messages.js";
import { CreateUnloadButton } from "./create-unload-button";
import { IndicatorFiltersPanel } from "./indicator-filters-panel";

type SearchVariant = "id" | "customer" | "supplier";

interface IndicatorLayoutProps {
  label: string;
  title?: ReactNode;
  description?: ReactNode;
  totalCount?: number | bigint;
  searchVariant: SearchVariant;
  searchText: string;
  onSearchVariantChange: (v: SearchVariant) => void;
  onSearchTextChange: (v: string) => void;
  years?: number[];
  year?: number;
  onYearChange?: (v: number | undefined) => void;
  status?: number;
  onStatusChange?: (v: number | undefined) => void;
  page: number;
  totalPages: number;
  onPageChange: (p: number) => void;
  isLoading: boolean;
  isFetching?: boolean;
  filters?: ReactNode;
  filterRows?: ReactNode;
  unloadIndicator?: number;
  className?: string;
  contentClassName?: string;
  children: ReactNode;
}

interface IndicatorLayoutRootProps {
  className?: string;
  children: ReactNode;
}

interface IndicatorHeaderProps {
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
  year?: number;
  onYearChange?: (v: number | undefined) => void;
  isLoading?: boolean;
  onPageReset?: () => void;
}

interface IndicatorStatusFilterProps {
  status?: number;
  onStatusChange?: (v: number | undefined) => void;
  onPageReset?: () => void;
}

interface IndicatorFiltersProps {
  children: ReactNode;
}

interface IndicatorContentProps {
  isLoading: boolean;
  isFetching?: boolean;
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

function IndicatorHeader({
  title,
  description,
  totalCount,
  action,
}: IndicatorHeaderProps) {
  return (
    <Page.Header className="xl:flex-row">
      <div className="flex flex-col gap-2">
        {title ? <Page.Heading>{title}</Page.Heading> : null}
        <Page.Description>
          <span className="flex flex-col items-start gap-2">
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
          value={searchText}
          onChange={(event) => {
            onSearchTextChange(event.target.value);
            onPageReset?.();
          }}
        />
      </FilterField>
    </>
  );
}

function IndicatorYearFilter({
  years,
  year,
  onYearChange,
  isLoading = false,
  onPageReset,
}: IndicatorYearFilterProps) {
  const defaultYear = getLatestAvailableYear(years);

  if (!onYearChange || (!isLoading && (!years || years.length === 0))) {
    return null;
  }

  return (
    <FilterField
      label={m.indicator_layout_year()}
      className="min-w-32 flex-1 md:max-w-36"
    >
      <Select
        value={year?.toString() ?? `${defaultYear ?? ""}`}
        disabled={isLoading}
        onValueChange={(value) => {
          onYearChange(parseInt(value));
          onPageReset?.();
        }}
      >
        <SelectTrigger className="w-full">
          <SelectValue placeholder={m.indicator_layout_year()} />
        </SelectTrigger>
        <SelectContent>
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

function IndicatorStatusFilter({
  status,
  onStatusChange,
  onPageReset,
}: IndicatorStatusFilterProps) {
  const statusLabels = useIndicatorStatusLabels();

  if (!onStatusChange) {
    return null;
  }

  return (
    <FilterField
      label={m.indicator_layout_status()}
      className="min-w-36 flex-1 md:max-w-40"
    >
      <Select
        value={status?.toString() ?? "all"}
        onValueChange={(value) => {
          onStatusChange(value === "all" ? undefined : parseInt(value));
          onPageReset?.();
        }}
      >
        <SelectTrigger className="w-full">
          <SelectValue placeholder={m.indicator_layout_status()} />
        </SelectTrigger>
        <SelectContent>
          <SelectItem value="all">
            {m.indicator_layout_all_statuses()}
          </SelectItem>
          {Object.entries(statusLabels).map(([key, item]) => (
            <SelectItem key={key} value={key}>
              {item}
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
          onClick={() => onPageChange(Math.max(1, page - 1))}
          disabled={page <= 1}
        >
          <ChevronLeft data-icon="inline-start" />
        </Button>
        <Button
          variant="outline"
          size="sm"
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
  onYearChange,
  status,
  onStatusChange,
  page,
  totalPages,
  onPageChange,
  isLoading,
  isFetching = false,
  filters,
  filterRows,
  unloadIndicator,
  className,
  contentClassName,
  children,
}: IndicatorLayoutProps) {
  const resetPage = () => onPageChange(1);

  return (
    <IndicatorLayoutRoot className={className}>
      <IndicatorHeader
        title={title}
        description={description}
        totalCount={totalCount}
        action={
          unloadIndicator != null ? (
            <CreateUnloadButton
              indicator={unloadIndicator}
              disabled={isLoading}
              page={page}
              year={year ?? getLatestAvailableYear(years)}
              searchText={
                searchVariant !== "customer"
                  ? searchText
                  : searchText || undefined
              }
              searchVariant={searchVariant}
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
            onYearChange={onYearChange}
            isLoading={isLoading}
            onPageReset={resetPage}
          />
          <IndicatorStatusFilter
            status={status}
            onStatusChange={onStatusChange}
            onPageReset={resetPage}
          />
          {filters}
        </div>

        {filterRows ? (
          <div className="flex flex-wrap items-end gap-3">{filterRows}</div>
        ) : null}
      </IndicatorFilters>

      <IndicatorContent
        isLoading={isLoading}
        isFetching={isFetching}
        className={contentClassName}
      >
        {children}
      </IndicatorContent>

      <IndicatorPagination
        page={page}
        totalPages={totalPages}
        totalCount={totalCount}
        onPageChange={onPageChange}
      />
    </IndicatorLayoutRoot>
  );
}

IndicatorLayout.Root = IndicatorLayoutRoot;
IndicatorLayout.Header = IndicatorHeader;
IndicatorLayout.Filters = IndicatorFilters;
IndicatorLayout.SearchControls = IndicatorSearchControls;
IndicatorLayout.YearFilter = IndicatorYearFilter;
IndicatorLayout.StatusFilter = IndicatorStatusFilter;
IndicatorLayout.Content = IndicatorContent;
IndicatorLayout.Pagination = IndicatorPagination;
