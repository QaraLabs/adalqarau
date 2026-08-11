import { AlertTriangle, Check } from "lucide-react";
import { ActiveFilters } from "@/components/filter-layout";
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
import type {
  CompanySearchIndicatorConfig,
  IndicatorKey,
} from "./-company-search.config";
import { COMPANY_SEARCH_COPY } from "./-company-search.config";

type CompanySearchFiltersProps = {
  indicatorConfig: readonly CompanySearchIndicatorConfig[];
  locale: keyof typeof COMPANY_SEARCH_COPY;
  enabled: Set<IndicatorKey>;
  minimumSignals?: number;
  onEnabledChange: (enabled: Set<IndicatorKey>) => void;
  onMinimumSignalsChange: (value: number | undefined) => void;
  query: string;
  onQueryChange: (value: string) => void;
  sortBy: CompanySearchSort;
  onSortChange: (sort: CompanySearchSort) => void;
  isFetching: boolean;
  isPending: boolean;
  hasInput: boolean;
  isQueryValid: boolean;
};

export function CompanySearchFilters({
  indicatorConfig,
  locale,
  enabled,
  minimumSignals,
  onEnabledChange,
  onMinimumSignalsChange,
  query,
  onQueryChange,
  sortBy,
  onSortChange,
  isFetching,
  isPending,
  hasInput,
  isQueryValid,
}: CompanySearchFiltersProps) {
  const copy = COMPANY_SEARCH_COPY[locale];
  const indicatorLabels = useIndicatorLabels();

  function toggleIndicator(key: IndicatorKey) {
    const next = new Set(enabled);
    if (next.has(key)) next.delete(key);
    else next.add(key);
    onEnabledChange(next);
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
                onEnabledChange(
                  new Set(indicatorConfig.map((config) => config.key)),
                );
              }}
            >
              {copy.selectAll}
            </Button>
            <Button
              variant="ghost"
              size="sm"
              onClick={() => {
                onEnabledChange(new Set());
              }}
            >
              {copy.clearAll}
            </Button>
          </div>
        </div>
        <div className="grid grid-cols-1 gap-2 xl:grid-cols-2 2xl:grid-cols-4">
          {indicatorConfig.map((config) => {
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
        <Input
          className="w-full sm:w-48"
          type="number"
          min={0}
          value={minimumSignals ?? ""}
          placeholder={m.company_search_minimum_signals()}
          onChange={(event) =>
            onMinimumSignalsChange(
              event.target.value ? Number(event.target.value) : undefined,
            )
          }
        />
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
      <ActiveFilters
        appliedLabel={m.indicator_layout_applied_filters()}
        clearAllLabel={m.indicator_layout_clear_all()}
        filters={[
          ...(query
            ? [
                {
                  id: "query",
                  label: copy.company,
                  value: query,
                  onRemove: () => onQueryChange(""),
                },
              ]
            : []),
          ...(minimumSignals != null
            ? [
                {
                  id: "minimum-signals",
                  label: m.company_search_minimum_signals(),
                  value: String(minimumSignals),
                  onRemove: () => onMinimumSignalsChange(undefined),
                },
              ]
            : []),
          ...(enabled.size !== indicatorConfig.length
            ? [
                {
                  id: "indicators",
                  label: copy.indicatorFilter,
                  value: String(enabled.size),
                  onRemove: () =>
                    onEnabledChange(
                      new Set(indicatorConfig.map((item) => item.key)),
                    ),
                },
              ]
            : []),
        ]}
        onClearAll={() => {
          onQueryChange("");
          onMinimumSignalsChange(undefined);
          onEnabledChange(new Set(indicatorConfig.map((item) => item.key)));
        }}
      />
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
