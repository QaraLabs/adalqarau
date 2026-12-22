import { AlertTriangle, ChevronDown, ListFilter } from "lucide-react";
import { DebouncedInput } from "@/components/debounced-input";
import { ActiveFilters } from "@/components/filter-layout";
import { IndicatorCode } from "@/components/indicators/indicator-code";
import { Button } from "@/components/ui/button";
import { Checkbox } from "@/components/ui/checkbox";
import { Input } from "@/components/ui/input";
import {
  Popover,
  PopoverContent,
  PopoverTrigger,
} from "@/components/ui/popover";
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select";
import { CompanySearchSort } from "@/lib/api/company-indicators";
import { useIndicatorLabels } from "@/lib/bindings";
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
  onClearFilters: () => void;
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
  onClearFilters,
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
      <div className="flex flex-wrap items-center gap-3">
        <Input
          className="w-full sm:w-80"
          aria-label={copy.companySearchPlaceholder}
          placeholder={copy.companySearchPlaceholder}
          value={query}
          onChange={(event) => onQueryChange(event.target.value)}
          autoComplete="off"
        />
        <Popover>
          <PopoverTrigger asChild>
            <Button
              variant="outline"
              className="w-full justify-between sm:w-auto"
            >
              <span className="inline-flex items-center gap-2">
                <ListFilter data-icon="inline-start" />
                {copy.indicatorFilter}
              </span>
              <span className="text-muted-foreground tabular-nums">
                {m.company_search_indicators_selected({
                  selected: enabled.size,
                  total: indicatorConfig.length,
                })}
              </span>
              <ChevronDown data-icon="inline-end" />
            </Button>
          </PopoverTrigger>
          <PopoverContent align="start" className="w-[min(28rem,90vw)] p-0">
            <div className="flex items-center justify-end gap-1 border-b p-1">
              <Button
                variant="ghost"
                size="sm"
                onClick={() =>
                  onEnabledChange(
                    new Set(indicatorConfig.map((config) => config.key)),
                  )
                }
              >
                {copy.selectAll}
              </Button>
              <Button
                variant="ghost"
                size="sm"
                onClick={() => onEnabledChange(new Set())}
              >
                {copy.clearAll}
              </Button>
            </div>
            <ul className="max-h-[min(24rem,60vh)] overflow-y-auto p-1">
              {indicatorConfig.map((config) => {
                const id = `company-search-indicator-${config.key}`;
                return (
                  <li key={config.key}>
                    <label
                      htmlFor={id}
                      className="flex cursor-pointer items-center gap-2 rounded-md px-2 py-1.5 text-sm hover:bg-muted"
                    >
                      <Checkbox
                        id={id}
                        checked={enabled.has(config.key)}
                        onCheckedChange={() => toggleIndicator(config.key)}
                      />
                      <IndicatorCode code={config.code} />
                      <span className="min-w-0 truncate">
                        {indicatorLabels[config.labelKey]}
                      </span>
                    </label>
                  </li>
                );
              })}
            </ul>
          </PopoverContent>
        </Popover>
        <Select
          value={String(sortBy)}
          onValueChange={(value) => onSortChange(Number(value))}
        >
          <SelectTrigger
            className="w-full sm:w-[16rem]"
            aria-label={copy.sortPlaceholder}
          >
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
        <DebouncedInput
          className="w-full sm:w-44"
          type="number"
          min={0}
          step={1}
          aria-label={m.company_search_minimum_signals()}
          placeholder={m.company_search_minimum_signals()}
          value={minimumSignals?.toString() ?? ""}
          onValueChange={(value) => {
            const count = Number(value);
            onMinimumSignalsChange(
              value && Number.isInteger(count) && count >= 0
                ? count
                : undefined,
            );
          }}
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
        onClearAll={onClearFilters}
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
