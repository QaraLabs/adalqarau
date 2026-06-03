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
import { getLocale } from "@/paraglide/runtime.js";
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

const copyByLocale = {
  ru: {
    riskIndicator: "Риск-индикатор",
    records: "записей",
    description:
      "Сузьте выборку фильтрами и просматривайте результаты без визуального шума и лишних переходов.",
    searchBy: "Искать по полю",
    customerField: "Заказчик (название/БИН)",
    supplierField: "Поставщик (название/БИН)",
    idField: "ID записи",
    searchValue: "Значение для поиска",
    searchPlaceholder: {
      customer: "Введите название или БИН заказчика",
      supplier: "Введите название или БИН поставщика",
      id: "Введите ID записи",
    },
    year: "Год",
    allYears: "Все годы",
    status: "Статус",
    allStatuses: "Все статусы",
    page: (page: number, totalPages: number) =>
      `Страница ${page} из ${totalPages}`,
  },
  en: {
    riskIndicator: "Risk indicator",
    records: "records",
    description:
      "Narrow the dataset with filters and review results without visual noise or extra navigation.",
    searchBy: "Search by field",
    customerField: "Customer (name/BIN)",
    supplierField: "Supplier (name/BIN)",
    idField: "Record ID",
    searchValue: "Search value",
    searchPlaceholder: {
      customer: "Enter customer name or BIN",
      supplier: "Enter supplier name or BIN",
      id: "Enter record ID",
    },
    year: "Year",
    allYears: "All years",
    status: "Status",
    allStatuses: "All statuses",
    page: (page: number, totalPages: number) => `Page ${page} of ${totalPages}`,
  },
  kk: {
    riskIndicator: "Тәуекел индикаторы",
    records: "жазба",
    description:
      "Іріктемені сүзгілермен нақтылап, нәтижелерді артық ауысусыз қараңыз.",
    searchBy: "Іздеу өрісі",
    customerField: "Тапсырыс беруші (атауы/БСН)",
    supplierField: "Жеткізуші (атауы/БСН)",
    idField: "Жазба ID",
    searchValue: "Іздеу мәні",
    searchPlaceholder: {
      customer: "Тапсырыс берушінің атауын немесе БСН енгізіңіз",
      supplier: "Жеткізушінің атауын немесе БСН енгізіңіз",
      id: "Жазба ID енгізіңіз",
    },
    year: "Жыл",
    allYears: "Барлық жылдар",
    status: "Мәртебе",
    allStatuses: "Барлық мәртебелер",
    page: (page: number, totalPages: number) => `${page}-бет / ${totalPages}`,
  },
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
  const locale = getLocale();
  const statusLabels = useIndicatorStatusLabels();
  const copy = copyByLocale[locale];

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
              {copy.riskIndicator}
            </Badge>
            {showTitle ? (
              <h2 className="text-2xl font-semibold tracking-tight">{label}</h2>
            ) : null}
            {totalCount != null ? (
              <Badge variant="secondary" className="rounded-full px-3 py-1">
                {totalCount.toString()} {copy.records}
              </Badge>
            ) : null}
          </div>
          <p className="max-w-2xl text-sm leading-7 text-muted-foreground">
            {copy.description}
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
                {copy.searchBy}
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
                  <SelectItem value="customer">{copy.customerField}</SelectItem>
                  <SelectItem value="supplier">{copy.supplierField}</SelectItem>
                  <SelectItem value="id">{copy.idField}</SelectItem>
                </SelectContent>
              </Select>
            </div>

            <div className="relative min-w-[280px] flex-[1.8]">
              <p className="mb-1 text-xs text-muted-foreground">
                {copy.searchValue}
              </p>
              <Search className="absolute bottom-2 left-3 size-5 text-muted-foreground" />
              <Input
                className="pl-10"
                placeholder={copy.searchPlaceholder[searchVariant]}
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
                    <SelectValue placeholder={copy.year} />
                  </SelectTrigger>
                  <SelectContent>
                    {allowAllYears ? (
                      <SelectItem value="all">{copy.allYears}</SelectItem>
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
                    <SelectValue placeholder={copy.status} />
                  </SelectTrigger>
                  <SelectContent>
                    <SelectItem value="all">{copy.allStatuses}</SelectItem>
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
            {copy.page(page, totalPages)}
            {totalCount != null
              ? ` · ${totalCount.toString()} ${copy.records}`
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
