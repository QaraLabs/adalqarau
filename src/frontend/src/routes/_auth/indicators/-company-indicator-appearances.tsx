import type { IndicatorAppearance } from "@proto/company_indicators/v1/company_indicators_pb";
import { Link } from "@tanstack/react-router";
import { ExternalLink, X } from "lucide-react";
import { useState } from "react";
import { IndicatorDetailsCell } from "@/components/company-search/indicator-details-cell";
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
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table";
import { CompanyRole } from "@/lib/api/company-indicators";
import { useSortIndicatorLabels } from "@/lib/bindings";
import type { Locale } from "@/lib/locale";
import { localizedName } from "@/lib/localized-domain";
import { PRODUCT_INDICATOR_BY_SORT } from "@/lib/product-catalog";
import { m } from "@/paraglide/messages.js";
import { CompanyQueryError } from "./-company-query-error";
import { COMPANY_SEARCH_COPY, ROLE_LABEL } from "./-company-search.config";

type CompanyIndicatorAppearancesProps = {
  locale: Locale;
  bin: string;
  onBinChange: (value: string) => void;
  hasInput: boolean;
  isBinValid: boolean;
  debouncedBin: string;
  selectedYear: number;
  onYearChange: (year: number) => void;
  selectedCardLabel: string | null;
  clearSelectedCard: () => void;
  appearances: IndicatorAppearance[];
  isFetching: boolean;
  isLoading: boolean;
  isError: boolean;
  onRetry: () => void;
  page: number;
  totalPages: number;
  setPage: React.Dispatch<React.SetStateAction<number>>;
};

export function CompanyIndicatorAppearances({
  locale,
  bin,
  onBinChange,
  hasInput,
  isBinValid,
  debouncedBin,
  selectedYear,
  onYearChange,
  selectedCardLabel,
  clearSelectedCard,
  appearances,
  isFetching,
  isLoading,
  isError,
  onRetry,
  page,
  totalPages,
  setPage,
}: CompanyIndicatorAppearancesProps) {
  const copy = COMPANY_SEARCH_COPY[locale];
  const [currentYear] = useState(() => new Date().getFullYear());
  const years = Array.from(
    { length: Math.max(0, currentYear - 2015) },
    (_, i) => currentYear - i,
  );
  const sortIndicatorLabels = useSortIndicatorLabels();
  return (
    <>
      <div className="flex flex-wrap items-center gap-2">
        <Input
          className="h-9 w-full min-w-40 flex-1 sm:w-64"
          placeholder={copy.binPlaceholder}
          inputMode="numeric"
          autoComplete="off"
          value={bin}
          onChange={(event) => onBinChange(event.target.value)}
        />
        {hasInput && !isBinValid && debouncedBin === bin.trim() && (
          <span className="text-xs text-destructive">{copy.binMustBe12}</span>
        )}
        <Select
          value={selectedYear != null ? String(selectedYear) : undefined}
          onValueChange={(value) => onYearChange(Number(value))}
        >
          <SelectTrigger className="w-32">
            <SelectValue placeholder={copy.yearPlaceholder} />
          </SelectTrigger>
          <SelectContent>
            <SelectItem value="0">{m.indicator_layout_all_years()}</SelectItem>
            {years.map((year) => (
              <SelectItem key={year} value={String(year)}>
                {year}
              </SelectItem>
            ))}
          </SelectContent>
        </Select>
        {selectedCardLabel && (
          <Badge
            variant="secondary"
            className="cursor-pointer gap-1"
            onClick={clearSelectedCard}
          >
            {selectedCardLabel}
            <X className="h-3 w-3" />
          </Badge>
        )}
      </div>

      {isBinValid && isError && (
        <CompanyQueryError onRetry={onRetry} isFetching={isFetching} />
      )}
      <div className="rounded-md border">
        <Table className="table-auto">
          <TableHeader>
            <TableRow>
              <TableHead className="whitespace-nowrap">ID</TableHead>
              <TableHead className="whitespace-nowrap">
                {copy.indicatorType}
              </TableHead>
              <TableHead className="whitespace-nowrap">{copy.role}</TableHead>
              <TableHead className="whitespace-nowrap">
                {copy.partner}
              </TableHead>
              <TableHead className="whitespace-nowrap">{copy.year}</TableHead>
              <TableHead className="whitespace-nowrap">
                {copy.details}
              </TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            {!hasInput ? (
              <EmptyRow message={copy.enterBinToLoad} />
            ) : !isBinValid ? (
              <EmptyRow message={copy.binMustBeExactly12} />
            ) : isLoading ? (
              Array.from({ length: 5 }).map((_, rowIndex) => (
                <TableRow key={rowIndex}>
                  {Array.from({ length: 6 }).map((_, cellIndex) => (
                    <TableCell key={cellIndex}>
                      <Skeleton className="h-5 w-full" />
                    </TableCell>
                  ))}
                </TableRow>
              ))
            ) : appearances.length > 0 ? (
              appearances.map((appearance) => {
                const route = PRODUCT_INDICATOR_BY_SORT.get(
                  appearance.indicatorType,
                );
                const id = String(appearance.id);
                const counterpartyName = localizedName(
                  appearance.counterparty,
                  locale,
                );
                return (
                  <TableRow
                    key={`${appearance.indicatorType}:${appearance.year}:${id}`}
                    className={isFetching ? "opacity-60" : ""}
                  >
                    <TableCell>
                      {route ? (
                        <Link
                          to={route.route}
                          search={{
                            ...("search" in route ? route.search : {}),
                            ...(route.route ===
                            "/indicators/contract-fragmentation"
                              ? { exactId: id }
                              : {}),
                            searchText: id,
                            searchVariant: "id",
                            year: appearance.year || undefined,
                          }}
                          className="inline-flex items-center gap-1 font-medium text-sky-600 underline-offset-4 hover:text-sky-500 hover:underline dark:text-sky-400 dark:hover:text-sky-300"
                          target="_blank"
                        >
                          {id}
                          <ExternalLink className="h-3 w-3" />
                        </Link>
                      ) : (
                        id
                      )}
                    </TableCell>
                    <TableCell>
                      <div className="flex flex-wrap items-center gap-2">
                        <span>
                          {sortIndicatorLabels[appearance.indicatorType] ??
                            String(appearance.indicatorType)}
                        </span>
                      </div>
                    </TableCell>
                    <TableCell className="whitespace-nowrap">
                      {appearance.role === CompanyRole.TENDER_PARTICIPANT
                        ? m.role_participant()
                        : (ROLE_LABEL[locale][appearance.role] ??
                          String(appearance.role))}
                    </TableCell>
                    <TableCell>
                      {appearance.counterparty?.bin ? (
                        <div className="space-y-0.5">
                          <div className="font-mono text-xs">
                            {appearance.counterparty.bin}
                          </div>
                          {counterpartyName && (
                            <div className="text-xs text-muted-foreground">
                              {counterpartyName}
                            </div>
                          )}
                        </div>
                      ) : (
                        <span className="text-muted-foreground">-</span>
                      )}
                    </TableCell>
                    <TableCell className="whitespace-nowrap">
                      {appearance.year || "-"}
                    </TableCell>
                    <TableCell className="min-w-[280px]">
                      <IndicatorDetailsCell
                        details={appearance.details}
                        copy={copy}
                        locale={locale}
                      />
                    </TableCell>
                  </TableRow>
                );
              })
            ) : isError ? null : (
              <EmptyRow message={copy.noData} />
            )}
          </TableBody>
        </Table>
      </div>

      {totalPages > 1 && (
        <div className="flex items-center justify-center gap-2">
          <Button
            variant="outline"
            size="sm"
            disabled={page <= 1}
            onClick={() => setPage((current) => current - 1)}
          >
            {copy.previous}
          </Button>
          <span className="text-sm text-muted-foreground">
            {page} / {totalPages}
          </span>
          <Button
            variant="outline"
            size="sm"
            disabled={page >= totalPages}
            onClick={() => setPage((current) => current + 1)}
          >
            {copy.next}
          </Button>
        </div>
      )}
    </>
  );
}

function EmptyRow({ message }: { message: string }) {
  return (
    <TableRow>
      <TableCell
        colSpan={6}
        className="py-12 text-center text-muted-foreground"
      >
        {message}
      </TableCell>
    </TableRow>
  );
}
