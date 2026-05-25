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
import { INDICATOR_STATUS_LABELS } from "@/lib/bindings";
import { cn } from "@/lib/utils";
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
  extraFilters?: React.ReactNode;
  extraFiltersBelow?: boolean;
  unloadIndicator?: number;
  allowAllYears?: boolean;
  className?: string;
  contentClassName?: string;
  children: React.ReactNode;
}

const SEARCH_FIELD_LABELS = {
  customer: "названию или БИН заказчика",
  supplier: "названию или БИН поставщика",
  id: "ID записи",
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
  extraFilters,
  extraFiltersBelow = false,
  unloadIndicator,
  allowAllYears = true,
  className,
  contentClassName,
  children,
}: IndicatorLayoutProps) {
  return (
    <div
      className={cn(
        "flex min-w-0 flex-col gap-5 overflow-x-hidden pb-6",
        className,
      )}
    >
      <div className="flex flex-col gap-4 xl:flex-row xl:items-start xl:justify-between">
        <div className="flex flex-col gap-3">
          <div className="flex flex-wrap items-center gap-2.5">
            <Badge variant="outline" className="rounded-full px-3 py-1">
              Риск-индикатор
            </Badge>
            {showTitle ? (
              <h2 className="text-2xl font-semibold tracking-tight">{label}</h2>
            ) : null}
            {totalCount != null ? (
              <Badge variant="secondary" className="rounded-full px-3 py-1">
                {totalCount.toString()} записей
              </Badge>
            ) : null}
          </div>
          <p className="max-w-2xl text-sm leading-7 text-muted-foreground">
            Сузьте выборку фильтрами и просматривайте результаты без визуального
            шума и лишних переходов.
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
                Искать по полю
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
                    Заказчик (название/БИН)
                  </SelectItem>
                  <SelectItem value="supplier">
                    Поставщик (название/БИН)
                  </SelectItem>
                  <SelectItem value="id">ID записи</SelectItem>
                </SelectContent>
              </Select>
            </div>

            <div className="relative min-w-[280px] flex-[1.8]">
              <p className="mb-1 text-xs text-muted-foreground">
                Значение для поиска
              </p>
              <Search className="absolute bottom-2 left-3 size-5 text-muted-foreground" />
              <Input
                className="pl-10"
                placeholder={`Введите ${SEARCH_FIELD_LABELS[searchVariant]}`}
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
                    <SelectValue placeholder="Год" />
                  </SelectTrigger>
                  <SelectContent>
                    {allowAllYears ? (
                      <SelectItem value="all">Все годы</SelectItem>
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
                    <SelectValue placeholder="Статус" />
                  </SelectTrigger>
                  <SelectContent>
                    <SelectItem value="all">Все статусы</SelectItem>
                    {Object.entries(INDICATOR_STATUS_LABELS).map(
                      ([key, item]) => (
                        <SelectItem key={key} value={key}>
                          {item}
                        </SelectItem>
                      ),
                    )}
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

      <div className={cn("max-w-full min-w-0", contentClassName)}>
        {isLoading ? (
          <div className="flex flex-col gap-2 p-4">
            {Array.from({ length: 5 }).map((_, index) => (
              <Skeleton key={index} className="h-12 w-full" />
            ))}
          </div>
        ) : (
          children
        )}
      </div>

      {totalPages > 1 ? (
        <div className="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
          <p className="text-xs text-muted-foreground">
            Страница {page} из {totalPages}
            {totalCount != null ? ` · ${totalCount.toString()} записей` : ""}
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
