import {
  ArrowDownUp,
  Check,
  Clock,
  Download,
  Link2,
  SlidersHorizontal,
  TrendingUp,
} from "lucide-react";
import { useState } from "react";
import { InlinePending } from "@/components/data-state";
import { DebouncedInput } from "@/components/debounced-input";
import {
  ActiveFilters,
  FilterField,
  FilterGrid,
} from "@/components/filter-layout";
import {
  NumberField,
  NumberFieldDecrement,
  NumberFieldGroup,
  NumberFieldIncrement,
  NumberFieldInput,
} from "@/components/reui/number-field";
import { Button } from "@/components/ui/button";
import { DatePicker } from "@/components/ui/date-picker";
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select";
import { ToggleGroup, ToggleGroupItem } from "@/components/ui/toggle-group";
import { localizedTradeMethodName } from "@/lib/localized-domain";
import type { RiskBand } from "@/lib/risk-band";
import { RISK_BANDS, parseRiskBand } from "@/lib/risk-band";
import { m } from "@/paraglide/messages.js";
import { getLocale } from "@/paraglide/runtime.js";
import type { SuspiciousContractsCopy } from "./-suspicious-contracts.copy";
import type {
  QueueMode,
  SuspiciousContractsSearchPatch,
} from "./-suspicious-contracts.model";
import {
  CONTRACT_STATUS_OPTIONS,
  QUEUE_MODES,
} from "./-suspicious-contracts.model";

export type SuspiciousContractsFiltersViewModel = {
  copy: SuspiciousContractsCopy;
  accessibleRegions: number[];
  regionLabels: Record<number, string>;
  activeQueueMode: QueueMode;
  regionId?: number;
  riskLevel?: RiskBand;
  minScore: string;
  maxScore: string;
  fromDate: string;
  toDate: string;
  customerBin: string;
  supplierBin: string;
  contractStatus: string;
  faktTradeMethod?: string;
  pageSize: number;
  tradeMethods: string[];
  hasActiveFilters: boolean;
  copied: boolean;
  exportPending: boolean;
};

type SuspiciousContractsFiltersActions = {
  update: (patch: SuspiciousContractsSearchPatch) => void;
  applyQueueMode: (mode: QueueMode) => void;
  clearFilters: () => void;
  copyLink: () => void;
  requestExport: () => void;
};

export function SuspiciousContractsFilters({
  view,
  actions,
}: {
  view: SuspiciousContractsFiltersViewModel;
  actions: SuspiciousContractsFiltersActions;
}) {
  const locale = getLocale();
  const {
    copy,
    accessibleRegions,
    regionLabels,
    activeQueueMode,
    regionId,
    riskLevel,
    minScore,
    maxScore,
    fromDate,
    toDate,
    customerBin,
    supplierBin,
    contractStatus,
    faktTradeMethod,
    pageSize,
    tradeMethods,
    hasActiveFilters,
    copied,
    exportPending,
  } = view;
  const { update, applyQueueMode, clearFilters, copyLink } = actions;

  const advancedActive =
    !!minScore ||
    !!maxScore ||
    !!fromDate ||
    !!toDate ||
    !!contractStatus ||
    !!faktTradeMethod ||
    pageSize !== 50;
  const contractStatusOption = CONTRACT_STATUS_OPTIONS.find(
    (option) => option.value === contractStatus,
  );
  const [showAdvanced, setShowAdvanced] = useState(advancedActive);

  return (
    <section className="flex min-w-0 flex-col gap-3">
      <div className="flex flex-wrap items-center gap-2">
        <ToggleGroup
          type="single"
          value={activeQueueMode}
          onValueChange={(value) => {
            if (value) applyQueueMode(value as QueueMode);
          }}
          variant="outline"
          aria-label={copy.investigationQueue}
          className="max-w-full overflow-x-auto"
        >
          {QUEUE_MODES.map((mode) => {
            const Icon =
              mode === "fresh"
                ? Clock
                : mode === "amount"
                  ? TrendingUp
                  : ArrowDownUp;

            return (
              <ToggleGroupItem
                key={mode}
                value={mode}
                title={copy.queueModes[mode].description}
              >
                <Icon data-icon="inline-start" />
                {copy.queueModes[mode].label}
              </ToggleGroupItem>
            );
          })}
        </ToggleGroup>
        <div className="ml-auto flex items-center gap-2">
          {hasActiveFilters && (
            <Button variant="ghost" size="sm" onClick={clearFilters}>
              {copy.reset}
            </Button>
          )}
          <Button
            variant="outline"
            size="icon"
            title={copied ? copy.copied : copy.copyFilterLink}
            aria-label={copied ? copy.copied : copy.copyFilterLink}
            onClick={copyLink}
          >
            {copied ? (
              <Check data-icon="inline-start" />
            ) : (
              <Link2 data-icon="inline-start" />
            )}
          </Button>
          <Button
            size="sm"
            variant="outline"
            disabled={exportPending}
            onClick={actions.requestExport}
          >
            {exportPending ? (
              <InlinePending />
            ) : (
              <Download data-icon="inline-start" />
            )}
            {copy.requestExport}
          </Button>
        </div>
      </div>
      <FilterGrid>
        {/* Region */}
        {accessibleRegions.length > 1 && (
          <FilterField label={copy.region}>
            <Select
              value={regionId ? String(regionId) : "all"}
              onValueChange={(v) =>
                update({ regionId: v === "all" ? undefined : Number(v) })
              }
            >
              <SelectTrigger aria-label={copy.region}>
                <SelectValue placeholder={copy.allRegions} />
              </SelectTrigger>
              <SelectContent>
                <SelectItem value="all">{copy.allRegions}</SelectItem>
                {accessibleRegions.map((r) => (
                  <SelectItem key={r} value={String(r)}>
                    {regionLabels[r] ?? String(r)}
                  </SelectItem>
                ))}
              </SelectContent>
            </Select>
          </FilterField>
        )}

        {/* Risk level */}
        <FilterField label={copy.riskLevel}>
          <Select
            value={riskLevel ?? "any"}
            onValueChange={(v) => update({ riskLevel: parseRiskBand(v) })}
          >
            <SelectTrigger aria-label={copy.riskLevel}>
              <SelectValue placeholder={copy.any} />
            </SelectTrigger>
            <SelectContent>
              <SelectItem value="any">{copy.any}</SelectItem>
              {RISK_BANDS.map((band) => (
                <SelectItem key={band} value={band}>
                  {copy.riskOptions[band]}
                </SelectItem>
              ))}
            </SelectContent>
          </Select>
        </FilterField>

        {/* Customer BIN */}
        <FilterField label={copy.customerBin}>
          <DebouncedInput
            aria-label={copy.customerBin}
            inputMode="numeric"
            placeholder={copy.enterBin}
            maxLength={12}
            value={customerBin}
            onValueChange={(value) =>
              update({ customerBin: value.trim() || undefined })
            }
          />
        </FilterField>

        {/* Supplier BIN */}
        <FilterField label={copy.supplierBin}>
          <DebouncedInput
            aria-label={copy.supplierBin}
            inputMode="numeric"
            placeholder={copy.enterBin}
            maxLength={12}
            value={supplierBin}
            onValueChange={(value) =>
              update({ supplierBin: value.trim() || undefined })
            }
          />
        </FilterField>

        <div className="flex items-end">
          <Button
            variant="ghost"
            size="sm"
            aria-expanded={showAdvanced}
            onClick={() => setShowAdvanced((value) => !value)}
          >
            <SlidersHorizontal data-icon="inline-start" />
            {m.suspicious_contracts_more_filters()}
          </Button>
        </div>
      </FilterGrid>
      {showAdvanced ? (
        <FilterGrid>
          <FilterField label={copy.minScore}>
            <NumberField
              min={0}
              max={100}
              step={1}
              value={minScore ? Number(minScore) : null}
              onValueChange={(value) =>
                update({
                  minScore: value === null ? undefined : String(value),
                })
              }
            >
              <NumberFieldGroup>
                <NumberFieldDecrement />
                <NumberFieldInput
                  aria-label={copy.minScore}
                  placeholder="0–100"
                />
                <NumberFieldIncrement />
              </NumberFieldGroup>
            </NumberField>
          </FilterField>
          <FilterField label={copy.maxScore}>
            <NumberField
              min={0}
              max={100}
              step={1}
              value={maxScore ? Number(maxScore) : null}
              onValueChange={(value) =>
                update({
                  maxScore: value === null ? undefined : String(value),
                })
              }
            >
              <NumberFieldGroup>
                <NumberFieldDecrement />
                <NumberFieldInput
                  aria-label={copy.maxScore}
                  placeholder="0–100"
                />
                <NumberFieldIncrement />
              </NumberFieldGroup>
            </NumberField>
          </FilterField>

          <FilterField label={copy.updatedFrom}>
            <DatePicker
              label={copy.updatedFrom}
              value={fromDate}
              onChange={(value) => update({ fromDate: value || undefined })}
            />
          </FilterField>
          <FilterField label={copy.updatedTo}>
            <DatePicker
              label={copy.updatedTo}
              value={toDate}
              onChange={(value) => update({ toDate: value || undefined })}
            />
          </FilterField>

          {/* Contract status */}
          <FilterField label={copy.contractStatus}>
            <Select
              value={contractStatusOption?.value ?? "all"}
              onValueChange={(v) =>
                update({ contractStatus: v === "all" ? undefined : v })
              }
            >
              <SelectTrigger aria-label={copy.contractStatus}>
                <SelectValue placeholder={copy.allStatuses} />
              </SelectTrigger>
              <SelectContent>
                <SelectItem value="all">{copy.allStatuses}</SelectItem>
                {CONTRACT_STATUS_OPTIONS.map((o) => (
                  <SelectItem key={o.value} value={o.value}>
                    {copy.contractStatuses[o.value]}
                  </SelectItem>
                ))}
              </SelectContent>
            </Select>
          </FilterField>

          {/* Trade method */}
          {tradeMethods && tradeMethods.length > 0 && (
            <FilterField label={copy.procurementType}>
              <Select
                value={faktTradeMethod ?? "all"}
                onValueChange={(v) =>
                  update({ faktTradeMethod: v === "all" ? undefined : v })
                }
              >
                <SelectTrigger aria-label={copy.procurementType}>
                  <SelectValue placeholder={copy.allTypes} />
                </SelectTrigger>
                <SelectContent>
                  <SelectItem value="all">{copy.allTypes}</SelectItem>
                  {tradeMethods.map((m) => (
                    <SelectItem key={m} value={m}>
                      {localizedTradeMethodName(m, undefined, locale)}
                    </SelectItem>
                  ))}
                </SelectContent>
              </Select>
            </FilterField>
          )}

          {/* Page size */}
          <FilterField label={copy.pageSize}>
            <Select
              value={String(pageSize)}
              onValueChange={(v) => update({ pageSize: Number(v) })}
            >
              <SelectTrigger aria-label={copy.pageSize}>
                <SelectValue />
              </SelectTrigger>
              <SelectContent>
                <SelectItem value="25">25</SelectItem>
                <SelectItem value="50">50</SelectItem>
                <SelectItem value="100">100</SelectItem>
              </SelectContent>
            </Select>
          </FilterField>
        </FilterGrid>
      ) : null}

      <ActiveFilters
        appliedLabel={m.indicator_layout_applied_filters()}
        clearAllLabel={m.indicator_layout_clear_all()}
        filters={[
          ...(regionId
            ? [
                {
                  id: "region",
                  label: copy.region,
                  value: regionLabels[regionId] ?? String(regionId),
                  onRemove: () => update({ regionId: undefined }),
                },
              ]
            : []),
          ...(riskLevel
            ? [
                {
                  id: "risk-level",
                  label: copy.riskLevel,
                  value: copy.riskOptions[riskLevel],
                  onRemove: () => update({ riskLevel: undefined }),
                },
              ]
            : []),
          ...(minScore
            ? [
                {
                  id: "min-score",
                  label: copy.minScore,
                  value: minScore,
                  onRemove: () => update({ minScore: undefined }),
                },
              ]
            : []),
          ...(maxScore
            ? [
                {
                  id: "max-score",
                  label: copy.maxScore,
                  value: maxScore,
                  onRemove: () => update({ maxScore: undefined }),
                },
              ]
            : []),
          ...(fromDate
            ? [
                {
                  id: "from-date",
                  label: copy.updatedFrom,
                  value: fromDate,
                  onRemove: () => update({ fromDate: undefined }),
                },
              ]
            : []),
          ...(toDate
            ? [
                {
                  id: "to-date",
                  label: copy.updatedTo,
                  value: toDate,
                  onRemove: () => update({ toDate: undefined }),
                },
              ]
            : []),
          ...(contractStatusOption
            ? [
                {
                  id: "contract-status",
                  label: copy.contractStatus,
                  value: copy.contractStatuses[contractStatusOption.value],
                  onRemove: () => update({ contractStatus: undefined }),
                },
              ]
            : []),
          ...(customerBin
            ? [
                {
                  id: "customer-bin",
                  label: copy.customerBin,
                  value: customerBin,
                  onRemove: () => update({ customerBin: undefined }),
                },
              ]
            : []),
          ...(supplierBin
            ? [
                {
                  id: "supplier-bin",
                  label: copy.supplierBin,
                  value: supplierBin,
                  onRemove: () => update({ supplierBin: undefined }),
                },
              ]
            : []),
          ...(faktTradeMethod
            ? [
                {
                  id: "trade-method",
                  label: copy.procurementType,
                  value: localizedTradeMethodName(
                    faktTradeMethod,
                    undefined,
                    locale,
                  ),
                  onRemove: () => update({ faktTradeMethod: undefined }),
                },
              ]
            : []),
        ]}
        onClearAll={clearFilters}
      />
    </section>
  );
}
