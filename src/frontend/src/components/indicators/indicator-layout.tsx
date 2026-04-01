import { ChevronLeft, ChevronRight, Search } from "lucide-react";
import { Button } from "@/components/ui/button";
import { Card, CardContent } from "@/components/ui/card";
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

interface IndicatorLayoutProps {
  label: string;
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
  cardClassName?: string;
  children: React.ReactNode;
}

export function IndicatorLayout({
  label,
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
  cardClassName,
  children,
}: IndicatorLayoutProps) {
  return (
    <div
      className={cn(
        "min-w-0 space-y-4 overflow-x-hidden px-3 py-4 sm:px-4",
        className,
      )}
    >
      <div className="flex items-center justify-between">
        <div>
          <h2 className="text-xl font-semibold">{label}</h2>
        </div>
        {unloadIndicator != null && (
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
        )}
      </div>

      <div className="flex flex-wrap items-center gap-2">
        <div className="flex max-w-md min-w-0 flex-1 overflow-hidden rounded-md border">
          <Select
            value={searchVariant}
            onValueChange={(v: "id" | "customer" | "supplier") => {
              onSearchVariantChange(v);
              onPageChange(1);
            }}
          >
            <SelectTrigger className="w-32 shrink-0 rounded-none border-0 border-r text-xs">
              <SelectValue />
            </SelectTrigger>
            <SelectContent>
              <SelectItem value="customer">Заказчик</SelectItem>
              <SelectItem value="supplier">Поставщик</SelectItem>
              <SelectItem value="id">ID</SelectItem>
            </SelectContent>
          </Select>
          <div className="relative flex-1">
            <Search className="absolute top-1/2 left-2.5 h-3.5 w-3.5 -translate-y-1/2 text-muted-foreground" />
            <Input
              className="h-9 rounded-none border-0 pl-8 text-sm"
              placeholder="Поиск..."
              value={searchText}
              onChange={(e) => {
                onSearchTextChange(e.target.value);
                onPageChange(1);
              }}
            />
          </div>
        </div>

        {years && years.length > 0 && onYearChange && (
          <Select
            value={
              year?.toString() ??
              (allowAllYears ? "all" : (years[0]?.toString() ?? ""))
            }
            onValueChange={(v) => {
              onYearChange(v === "all" ? undefined : parseInt(v));
              onPageChange(1);
            }}
          >
            <SelectTrigger className="h-9 w-28 text-sm">
              <SelectValue placeholder="Год" />
            </SelectTrigger>
            <SelectContent>
              {allowAllYears ? (
                <SelectItem value="all">Все годы</SelectItem>
              ) : null}
              {years.map((y) => (
                <SelectItem key={y} value={y.toString()}>
                  {y}
                </SelectItem>
              ))}
            </SelectContent>
          </Select>
        )}

        {onStatusChange && (
          <Select
            value={status?.toString() ?? "all"}
            onValueChange={(v) => {
              onStatusChange(v === "all" ? undefined : parseInt(v));
              onPageChange(1);
            }}
          >
            <SelectTrigger className="h-9 w-40 text-sm">
              <SelectValue placeholder="Статус" />
            </SelectTrigger>
            <SelectContent>
              <SelectItem value="all">Все статусы</SelectItem>
              {Object.entries(INDICATOR_STATUS_LABELS).map(([k, label]) => (
                <SelectItem key={k} value={k}>
                  {label}
                </SelectItem>
              ))}
            </SelectContent>
          </Select>
        )}

        {!extraFiltersBelow && extraFilters}
      </div>

      {extraFiltersBelow && extraFilters && (
        <div className="flex flex-wrap gap-4">{extraFilters}</div>
      )}

      <Card className={cn("max-w-full min-w-0 overflow-hidden", cardClassName)}>
        <CardContent className="max-w-full min-w-0 p-0">
          {isLoading ? (
            <div className="space-y-2 p-4">
              {Array.from({ length: 5 }).map((_, i) => (
                <Skeleton key={i} className="h-12 w-full" />
              ))}
            </div>
          ) : (
            children
          )}
        </CardContent>
      </Card>

      {totalPages > 1 && (
        <div className="flex items-center justify-between">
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
              <ChevronLeft className="h-4 w-4" />
            </Button>
            <Button
              variant="outline"
              size="sm"
              onClick={() => onPageChange(Math.min(totalPages, page + 1))}
              disabled={page >= totalPages}
            >
              <ChevronRight className="h-4 w-4" />
            </Button>
          </div>
        </div>
      )}
    </div>
  );
}
