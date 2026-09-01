import {
  ArrowDownUp,
  Check,
  Clock,
  Download,
  Link2,
  TrendingUp,
} from "lucide-react";
import { InlinePending } from "@/components/data-state";
import {
  ActiveFilters,
  FilterActions,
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
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@/components/ui/card";
import { DatePicker } from "@/components/ui/date-picker";
import { Input } from "@/components/ui/input";
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select";
import { ToggleGroup, ToggleGroupItem } from "@/components/ui/toggle-group";
import { localizedTradeMethodName } from "@/lib/localized-domain";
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
  riskLevel?: string;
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
  highPresetActive: boolean;
  score80PresetActive: boolean;
  new24PresetActive: boolean;
  hasActiveFilters: boolean;
  copied: boolean;
  exportPending: boolean;
};

type SuspiciousContractsFiltersActions = {
  update: (patch: SuspiciousContractsSearchPatch) => void;
  applyQueueMode: (mode: QueueMode) => void;
  applyPreset: (type: "high" | "score80" | "new24") => void;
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
    highPresetActive,
    score80PresetActive,
    new24PresetActive,
    hasActiveFilters,
    copied,
    exportPending,
  } = view;
  const { update, applyQueueMode, applyPreset, clearFilters, copyLink } =
    actions;

  return (
    <Card className="min-w-0">
      <CardHeader className="flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
        <div className="min-w-0">
          <CardTitle>{copy.investigationQueue}</CardTitle>
          <CardDescription>
            {copy.investigationQueueDescription}
          </CardDescription>
        </div>
        <Select
          value={activeQueueMode}
          onValueChange={(value) => applyQueueMode(value as QueueMode)}
        >
          <SelectTrigger className="w-full sm:w-[260px]">
            <SelectValue />
          </SelectTrigger>
          <SelectContent>
            {QUEUE_MODES.map((mode) => (
              <SelectItem key={mode} value={mode}>
                {copy.queueModes[mode].label}
              </SelectItem>
            ))}
          </SelectContent>
        </Select>
      </CardHeader>
      <CardContent>
        <ToggleGroup
          type="single"
          value={activeQueueMode}
          onValueChange={(value) => {
            if (value) applyQueueMode(value as QueueMode);
          }}
          className="mb-3 grid w-full min-w-0 gap-2 md:grid-cols-4"
          variant="outline"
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
                className="h-auto min-w-0 justify-start px-3 py-2 text-left"
              >
                <span className="flex min-w-0 flex-col gap-1">
                  <span className="flex min-w-0 items-center gap-2 text-sm font-medium">
                    <Icon data-icon="inline-start" />
                    <span className="truncate">
                      {copy.queueModes[mode].label}
                    </span>
                  </span>
                  <span className="truncate text-xs text-muted-foreground">
                    {copy.queueModes[mode].description}
                  </span>
                </span>
              </ToggleGroupItem>
            );
          })}
        </ToggleGroup>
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
                <SelectTrigger>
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
              onValueChange={(v) =>
                update({ riskLevel: v === "any" ? undefined : v })
              }
            >
              <SelectTrigger>
                <SelectValue placeholder={copy.any} />
              </SelectTrigger>
              <SelectContent>
                <SelectItem value="any">{copy.any}</SelectItem>
                <SelectItem value="high">{copy.highRiskOption}</SelectItem>
                <SelectItem value="medium">{copy.mediumRiskOption}</SelectItem>
                <SelectItem value="low">{copy.lowRiskOption}</SelectItem>
              </SelectContent>
            </Select>
          </FilterField>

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
                <NumberFieldInput placeholder="0-100" />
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
                <NumberFieldInput placeholder="0-100" />
                <NumberFieldIncrement />
              </NumberFieldGroup>
            </NumberField>
          </FilterField>

          {/* Date from */}
          <FilterField label={copy.updatedFrom}>
            <DatePicker
              value={fromDate}
              onChange={(value) => update({ fromDate: value || undefined })}
            />
          </FilterField>

          {/* Date to */}
          <FilterField label={copy.updatedTo}>
            <DatePicker
              value={toDate}
              onChange={(value) => update({ toDate: value || undefined })}
            />
          </FilterField>

          {/* Customer BIN */}
          <FilterField label={copy.customerBin}>
            <Input
              placeholder={copy.enterBin}
              maxLength={12}
              value={customerBin}
              onChange={(e) =>
                update({ customerBin: e.target.value || undefined })
              }
            />
          </FilterField>

          {/* Supplier BIN */}
          <FilterField label={copy.supplierBin}>
            <Input
              placeholder={copy.enterBin}
              maxLength={12}
              value={supplierBin}
              onChange={(e) =>
                update({ supplierBin: e.target.value || undefined })
              }
            />
          </FilterField>

          {/* Contract status */}
          <FilterField label={copy.contractStatus}>
            <Select
              value={contractStatus || "all"}
              onValueChange={(v) =>
                update({ contractStatus: v === "all" ? undefined : v })
              }
            >
              <SelectTrigger>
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
                <SelectTrigger>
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
              <SelectTrigger>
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

        <ActiveFilters
          className="mt-3"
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

        {/* Presets + actions */}
        <FilterActions className="mt-3">
          <span className="text-xs text-muted-foreground">{copy.quick}</span>
          <Button
            variant={highPresetActive ? "default" : "secondary"}
            size="sm"
            onClick={() => applyPreset("high")}
          >
            {copy.highRisk}
          </Button>
          <Button
            variant={score80PresetActive ? "default" : "secondary"}
            size="sm"
            onClick={() => applyPreset("score80")}
          >
            {copy.scoreAtLeast80}
          </Button>
          <Button
            variant={new24PresetActive ? "default" : "secondary"}
            size="sm"
            onClick={() => applyPreset("new24")}
          >
            {copy.last24Hours}
          </Button>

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
        </FilterActions>
      </CardContent>
    </Card>
  );
}
