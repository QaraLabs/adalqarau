import { ChevronLeft, ChevronRight, Search } from "lucide-react";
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
import { cn } from "@/lib/utils";
import { m } from "@/paraglide/messages.js";
import { CreateUnloadButton } from "./create-unload-button";
import { IndicatorFiltersPanel } from "./indicator-filters-panel";

interface IndicatorLayoutProps {
  label: string;
  showTitle?: boolean;
  totalCount?: number | bigint;
  searchVariant: "id" | "customer" | "supplier";
  searchText: string;
  onSearchVariantChange: (v: "id" | "customer" | "supplier") => void;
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
  extraFilters?: React.ReactNode;
  extraFiltersBelow?: boolean;
  unloadIndicator?: number;
  allowAllYears?: boolean;
  className?: string;
  contentClassName?: string;
  children: React.ReactNode;
}

const searchPlaceholderByVariant = {
  customer: m.indicator_layout_search_placeholder_customer,
  supplier: m.indicator_layout_search_placeholder_supplier,
  id: m.indicator_layout_search_placeholder_id,
} as const;

export function IndicatorLayout({
  label,
  showTitle = true,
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
  extraFilters,
  extraFiltersBelow = false,
  unloadIndicator,
  allowAllYears = true,
  className,
  contentClassName,
  children,
}: IndicatorLayoutProps) {
  const statusLabels = useIndicatorStatusLabels();

  return (
    <div
      className={cn(
        "flex min-w-0 flex-col gap-4 overflow-x-hidden pb-6",
        className,
      )}
    >
      <div className="flex flex-col gap-3 xl:flex-row xl:items-start xl:justify-between">
        <div className="flex flex-col gap-2">
          <div className="flex flex-wrap items-center gap-2.5">
            <Badge variant="outline" className="rounded-full px-3 py-1">
              {m.indicator_layout_risk_indicator()}
            </Badge>
            {showTitle ? (
              <h2 className="text-2xl font-semibold tracking-tight">{label}</h2>
            ) : null}
            {totalCount != null ? (
              <Badge variant="secondary" className="rounded-full px-3 py-1">
                {totalCount.toString()} {m.indicator_layout_records()}
              </Badge>
            ) : null}
          </div>
          <p className="max-w-2xl text-sm leading-6 text-muted-foreground">
            {m.indicator_layout_description()}
          </p>
        </div>
        {unloadIndicator != null ? (
          <CreateUnloadButton
            indicator={unloadIndicator}
            disabled={isLoading}
            page={page}
            searchText={
              searchVariant !== "customer"
                ? searchText
                : searchText || undefined
            }
            searchVariant={searchVariant}
          />
        ) : null}
      </div>

      <IndicatorFiltersPanel>
        <div className="flex flex-col gap-4">
          <div className="flex flex-wrap items-end gap-3">
            <div className="min-w-[180px] flex-1 md:max-w-[220px]">
              <p className="mb-1 text-xs text-muted-foreground">
                {m.indicator_layout_search_by()}
              </p>
              <Select
                value={searchVariant}
                onValueChange={(value: "id" | "customer" | "supplier") => {
                  onSearchVariantChange(value);
                  onPageChange(1);
                }}
              >
                <SelectTrigger className="w-full text-sm">
                  <SelectValue />
                </SelectTrigger>
                <SelectContent>
                  <SelectItem value="customer">
                    {m.indicator_layout_customer_field()}
                  </SelectItem>
                  <SelectItem value="supplier">
                    {m.indicator_layout_supplier_field()}
                  </SelectItem>
                  <SelectItem value="id">
                    {m.indicator_layout_id_field()}
                  </SelectItem>
                </SelectContent>
              </Select>
            </div>

            <div className="relative min-w-[280px] flex-[1.8]">
              <p className="mb-1 text-xs text-muted-foreground">
                {m.indicator_layout_search_value()}
              </p>
              <Search className="absolute bottom-2 left-3 size-5 text-muted-foreground" />
              <Input
                className="pl-10"
                placeholder={searchPlaceholderByVariant[searchVariant]()}
                value={searchText}
                onChange={(event) => {
                  onSearchTextChange(event.target.value);
                  onPageChange(1);
                }}
              />
            </div>

            {years && years.length > 0 && onYearChange ? (
              <div className="min-w-[180px] flex-1 md:max-w-[220px]">
                <Select
                  value={
                    year?.toString() ??
                    (allowAllYears ? "all" : (years[0]?.toString() ?? ""))
                  }
                  onValueChange={(value) => {
                    onYearChange(value === "all" ? undefined : parseInt(value));
                    onPageChange(1);
                  }}
                >
                  <SelectTrigger className="w-full text-sm">
                    <SelectValue placeholder={m.indicator_layout_year()} />
                  </SelectTrigger>
                  <SelectContent>
                    {allowAllYears ? (
                      <SelectItem value="all">
                        {m.indicator_layout_all_years()}
                      </SelectItem>
                    ) : null}
                    {years.map((currentYear) => (
                      <SelectItem
                        key={currentYear}
                        value={currentYear.toString()}
                      >
                        {currentYear}
                      </SelectItem>
                    ))}
                  </SelectContent>
                </Select>
              </div>
            ) : null}

            {onStatusChange ? (
              <div className="min-w-[180px] flex-1 md:max-w-[220px]">
                <Select
                  value={status?.toString() ?? "all"}
                  onValueChange={(value) => {
                    onStatusChange(
                      value === "all" ? undefined : parseInt(value),
                    );
                    onPageChange(1);
                  }}
                >
                  <SelectTrigger className="w-full text-sm">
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
              </div>
            ) : null}

            {!extraFiltersBelow && extraFilters ? extraFilters : null}
          </div>

          {extraFiltersBelow && extraFilters ? (
            <div className="flex flex-wrap items-end gap-3">{extraFilters}</div>
          ) : null}
        </div>
      </IndicatorFiltersPanel>

      <div className={cn("relative max-w-full min-w-0", contentClassName)}>
        {isFetching && !isLoading ? (
          <div className="absolute inset-x-0 top-0 z-10 h-0.5 overflow-hidden bg-muted">
            <div className="h-full w-1/3 animate-pulse bg-primary" />
          </div>
        ) : null}
        {isLoading ? (
          <div className="flex flex-col gap-2">
            {Array.from({ length: 5 }).map((_, index) => (
              <Skeleton key={index} className="h-12 w-full" />
            ))}
          </div>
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

      {totalPages > 1 ? (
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
              <ChevronLeft />
            </Button>
            <Button
              variant="outline"
              size="sm"
              onClick={() => onPageChange(Math.min(totalPages, page + 1))}
              disabled={page >= totalPages}
            >
              <ChevronRight />
            </Button>
          </div>
        </div>
      ) : null}
    </div>
  );
}
