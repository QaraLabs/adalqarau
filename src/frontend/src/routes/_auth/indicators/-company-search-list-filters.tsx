import type { Dispatch, SetStateAction } from "react";
import { AlertTriangle, Check } from "lucide-react";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select";
import {
  Tooltip,
  TooltipContent,
  TooltipProvider,
  TooltipTrigger,
} from "@/components/ui/tooltip";
import { CompanySearchSort } from "@/lib/api/company-indicators";
import { useIndicatorLabels } from "@/lib/bindings";
import { cn } from "@/lib/utils";
import { m } from "@/paraglide/messages.js";
import {
  COMPANY_SEARCH_COPY,
  INDICATOR_CONFIG
  
} from "./-company-search.config";
import type {IndicatorKey} from "./-company-search.config";

type CompanySearchFiltersProps = {
  locale: keyof typeof COMPANY_SEARCH_COPY;
  enabled: Set<IndicatorKey>;
  setEnabled: Dispatch<SetStateAction<Set<IndicatorKey>>>;
  query: string;
  onQueryChange: (value: string) => void;
  sortBy: CompanySearchSort;
  onSortChange: (sort: CompanySearchSort) => void;
  isFetching: boolean;
  isPending: boolean;
  hasInput: boolean;
  isQueryValid: boolean;
  resetPage: () => void;
};

export function CompanySearchFilters({
  locale,
  enabled,
  setEnabled,
  query,
  onQueryChange,
  sortBy,
  onSortChange,
  isFetching,
  isPending,
  hasInput,
  isQueryValid,
  resetPage,
}: CompanySearchFiltersProps) {
  const copy = COMPANY_SEARCH_COPY[locale];
  const indicatorLabels = useIndicatorLabels();

  function toggleIndicator(key: IndicatorKey) {
    setEnabled((previous) => {
      const next = new Set(previous);
      if (next.has(key)) next.delete(key);
      else next.add(key);
      return next;
    });
    resetPage();
  }

  return (
    <>
      <div className="flex flex-col gap-4 py-4">
        <div className="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
          <h4 className="text-sm font-medium">{copy.indicatorFilter}</h4>
          <div className="flex gap-2">
            <Button
              variant="ghost"
              size="sm"
              onClick={() => {
                setEnabled(
                  new Set(INDICATOR_CONFIG.map((config) => config.key)),
                );
                resetPage();
              }}
            >
              {copy.selectAll}
            </Button>
            <Button
              variant="ghost"
              size="sm"
              onClick={() => {
                setEnabled(new Set());
                resetPage();
              }}
            >
              {copy.clearAll}
            </Button>
          </div>
        </div>
        <div className="grid grid-cols-1 gap-2 xl:grid-cols-2 2xl:grid-cols-4">
          {INDICATOR_CONFIG.map((config) => {
            const isEnabled = enabled.has(config.key);
            const label = indicatorLabels[config.labelKey];
            return (
              <TooltipProvider key={config.key}>
                <Tooltip>
                  <TooltipTrigger asChild>
                    <button
                      className={cn(
                        "flex items-center gap-2 rounded-lg border px-3 py-2.5 text-sm transition",
                        isEnabled
                          ? "border-border bg-muted"
                          : "border-border bg-background opacity-60 hover:opacity-100",
                      )}
                      onClick={() => toggleIndicator(config.key)}
                    >
                      <div
                        className={cn(
                          "flex size-4 shrink-0 items-center justify-center rounded border",
                          isEnabled
                            ? "border-border bg-secondary text-secondary-foreground"
                            : "border-input bg-background",
                        )}
                      >
                        {isEnabled ? <Check className="h-3 w-3" /> : null}
                      </div>
                      <config.icon />
                      <span className="truncate">{label}</span>
                    </button>
                  </TooltipTrigger>
                  <TooltipContent>{label}</TooltipContent>
                </Tooltip>
              </TooltipProvider>
            );
          })}
        </div>
      </div>

      <div className="flex flex-wrap items-center gap-3">
        <Input
          className="w-full sm:w-[26rem]"
          placeholder={copy.companySearchPlaceholder}
          value={query}
          onChange={(event) => onQueryChange(event.target.value)}
          autoComplete="off"
        />
        <Select
          value={String(sortBy)}
          onValueChange={(value) => onSortChange(Number(value))}
        >
          <SelectTrigger className="w-full sm:w-[16rem]">
            <SelectValue placeholder={copy.sortPlaceholder} />
          </SelectTrigger>
          <SelectContent>
            <SelectItem value={String(CompanySearchSort.TOTAL_INDICATORS)}>
              {copy.sortByIndicators}
            </SelectItem>
            <SelectItem value={String(CompanySearchSort.RISK_SCORE)}>
              {copy.sortByRisk}
            </SelectItem>
          </SelectContent>
        </Select>
        {isFetching && !isPending ? (
          <span className="text-xs text-muted-foreground">
            {m.common_loading()}
          </span>
        ) : null}
        {hasInput && !isQueryValid ? (
          <span className="text-xs text-muted-foreground">
            {copy.minTwoChars}
          </span>
        ) : null}
      </div>
    </>
  );
}

export function CompanySearchEmptyState({ message }: { message: string }) {
  return (
    <div className="rounded-lg border bg-background py-12 text-center text-muted-foreground">
      <AlertTriangle className="mx-auto mb-4 h-12 w-12 opacity-50" />
      <p>{message}</p>
    </div>
  );
}
