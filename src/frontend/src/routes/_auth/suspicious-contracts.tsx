import { createFileRoute, useNavigate } from "@tanstack/react-router";
import { useState } from "react";
import { z } from "zod";
import { Page } from "@/components/page-shell";
import { SortIndicator, SortOrder } from "@/lib/api/proto";
import {
  useContractExecutionDetails,
  useSuspiciousContractHistory,
  useSuspiciousContracts,
  useSuspiciousContractsFilterOptions,
} from "@/lib/api/suspicious-contracts";
import { Indicator, useCreateUnload } from "@/lib/api/unloads";
import { useAuth } from "@/lib/auth-context";
import { ALL_REGIONS, useRegionLabels } from "@/lib/bindings";
import { m } from "@/paraglide/messages.js";
import { getLocale } from "@/paraglide/runtime.js";
import type {
  QueueMode,
  SuspiciousContractsSearch,
  SuspiciousContractsSearchPatch,
} from "./-suspicious-contracts.model";
import { SuspiciousContractsDetailSheet } from "./-suspicious-contracts-detail-sheet";
import { SuspiciousContractsFilters } from "./-suspicious-contracts-filters";
import { SuspiciousContractsMetaStatus } from "./-suspicious-contracts-meta-status";
import { SuspiciousContractsTable } from "./-suspicious-contracts-table";
import { getSuspiciousContractsCopy } from "./-suspicious-contracts.copy";
import {
  QUEUE_MODES,
  buildSuspiciousContractsDateStatusFilters,
  applySuspiciousContractsSearchPatch,
  getQueueModeConfig,
} from "./-suspicious-contracts.model";
import { formatCount } from "./-suspicious-contracts.view-model";

export const Route = createFileRoute("/_auth/suspicious-contracts")({
  validateSearch: z.object({
    page: z.number().optional().catch(undefined),
    pageSize: z.number().optional().catch(undefined),
    regionId: z.number().optional().catch(undefined),
    riskLevel: z.coerce.string().optional(),
    minScore: z.coerce.string().optional(),
    maxScore: z.coerce.string().optional(),
    fromDate: z.coerce.string().optional(),
    toDate: z.coerce.string().optional(),
    customerBin: z.coerce.string().optional(),
    supplierBin: z.coerce.string().optional(),
    sortBy: z.coerce.string().optional(),
    sortOrder: z.enum(["asc", "desc"]).optional(),
    contractStatus: z.coerce.string().optional(),
    faktTradeMethod: z.coerce.string().optional(),
    queueMode: z.enum(["risk", "fresh", "amount"]).optional(),
  }),
  component: SuspiciousContractsPage,
});

function SuspiciousContractsPage() {
  const { user, isAdmin } = useAuth();
  const locale = getLocale();
  const copy = getSuspiciousContractsCopy();
  const regionLabels = useRegionLabels();
  const navigate = useNavigate({ from: Route.fullPath });
  const {
    page = 1,
    pageSize = 50,
    regionId,
    riskLevel,
    minScore = "",
    maxScore = "",
    fromDate = "",
    toDate = "",
    customerBin = "",
    supplierBin = "",
    sortBy = "score",
    sortOrder = "desc",
    contractStatus = "",
    faktTradeMethod,
    queueMode = "risk",
  } = Route.useSearch();

  const [selectedId, setSelectedId] = useState<bigint | null>(null);
  const [copied, setCopied] = useState(false);

  function update(updates: SuspiciousContractsSearchPatch, resetPage = true) {
    void navigate({
      search: (prev: SuspiciousContractsSearch) =>
        applySuspiciousContractsSearchPatch(prev, updates, resetPage),
    });
  }

  const userRegions: number[] = user?.regions ?? [];
  const hasAllRegions = !userRegions.length || userRegions.includes(0);
  const accessibleRegions: number[] = hasAllRegions
    ? ALL_REGIONS
    : userRegions.filter((region) => region !== 0);
  const { data: filterOptionsData } = useSuspiciousContractsFilterOptions();
  const listRequest = {
    pagination: { page, limit: pageSize },
    commonFilters: {
      regions: regionId ? [regionId] : [],
      tradeMethods: faktTradeMethod ? [faktTradeMethod] : [],
      search: {
        customerBin: customerBin || undefined,
        supplierBin: supplierBin || undefined,
      },
    },
    priorityLevel: riskLevel || undefined,
    ...buildSuspiciousContractsDateStatusFilters(
      fromDate,
      toDate,
      contractStatus,
    ),
    minRiskScore: minScore ? Number(minScore) : undefined,
    maxRiskScore: maxScore ? Number(maxScore) : undefined,
    sort: {
      sortField: sortBy,
      indicator: SortIndicator.ALL,
      sortOrder: sortOrder === "asc" ? SortOrder.ASC : SortOrder.DESC,
    },
  };
  const { data, isLoading, isFetching } = useSuspiciousContracts(listRequest);
  const { data: historyData } = useSuspiciousContractHistory(selectedId);
  const { data: executionData, isLoading: executionLoading } =
    useContractExecutionDetails(selectedId);
  const exportMutation = useCreateUnload();

  const items = data?.items ?? [];
  const meta = data?.meta;
  const total = meta ? Number(meta.total) : 0;
  const formattedTotal = formatCount(total, locale);
  const totalPages = meta ? Math.max(1, Math.ceil(total / pageSize)) : 1;
  const activeQueueMode = QUEUE_MODES.includes(queueMode) ? queueMode : "risk";
  const displayedItems = items;
  const selectedContract = displayedItems.find(
    (contract) => contract.contractId === selectedId,
  );

  const [yesterdayStr] = useState(() => {
    const yesterday = new Date();
    yesterday.setDate(yesterday.getDate() - 1);
    return yesterday.toISOString().slice(0, 10);
  });
  const highPresetActive = riskLevel === "high";
  const score80PresetActive = minScore === "80";
  const new24PresetActive = fromDate === yesterdayStr;
  const hasActiveFilters =
    !!regionId ||
    !!fromDate ||
    !!toDate ||
    !!minScore ||
    !!maxScore ||
    !!riskLevel ||
    !!customerBin ||
    !!supplierBin ||
    !!contractStatus ||
    !!faktTradeMethod ||
    activeQueueMode !== "risk";

  function applyPreset(type: "high" | "score80" | "new24") {
    if (type === "high") {
      update({ riskLevel: highPresetActive ? undefined : "high" });
    } else if (type === "score80") {
      update({ minScore: score80PresetActive ? undefined : "80" });
    } else {
      update({ fromDate: new24PresetActive ? undefined : yesterdayStr });
    }
  }

  function clearFilters() {
    void navigate({
      search: () => ({
        sortBy: "score",
        sortOrder: "desc",
        pageSize: 50,
      }),
    });
  }

  function applyQueueMode(mode: QueueMode) {
    const config = getQueueModeConfig(mode);
    update({
      queueMode: mode === "risk" ? undefined : mode,
      sortBy: config.sortBy,
      sortOrder: config.sortOrder,
      minScore: config.minScore,
    });
  }

  function toggleSort(field: string) {
    if (sortBy === field) {
      update({ sortOrder: sortOrder === "desc" ? "asc" : "desc" });
    } else {
      update({ sortBy: field, sortOrder: "desc" });
    }
  }

  async function copyLink() {
    await navigator.clipboard.writeText(window.location.href);
    setCopied(true);
    setTimeout(() => setCopied(false), 1500);
  }

  return (
    <Page>
      <Page.Header>
        <div>
          <Page.Heading>{m.suspicious_contracts_title()}</Page.Heading>
          <Page.Description>
            {m.suspicious_contracts_subtitle({ total: formattedTotal })}.{" "}
            {m.suspicious_contracts_preventive_description()}{" "}
            {m.suspicious_contracts_high_risk_count()}.{" "}
            {m.suspicious_contracts_medium_risk_count()}.
          </Page.Description>
          <SuspiciousContractsMetaStatus meta={meta} />
        </div>
        <Page.Updating show={isFetching && !isLoading} />
      </Page.Header>

      <SuspiciousContractsFilters
        view={{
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
          tradeMethods: filterOptionsData?.options?.tradeMethods ?? [],
          highPresetActive,
          score80PresetActive,
          new24PresetActive,
          hasActiveFilters,
          copied,
          exportPending: exportMutation.isPending,
        }}
        actions={{
          update,
          applyQueueMode,
          applyPreset,
          clearFilters,
          copyLink: () => void copyLink(),
          requestExport: () =>
            exportMutation.mutate({
              indicator: Indicator.SUSPICIOUS_CONTRACTS,
              author: user?.username ?? "",
              request: {
                ...listRequest,
                suspiciousUpdatedFrom: listRequest.updatedFrom,
                suspiciousUpdatedThrough: listRequest.updatedThrough,
                suspiciousContractStatusIds: listRequest.contractStatusIds,
                isFetchAll: true,
              },
            }),
        }}
      />

      <SuspiciousContractsTable
        view={{
          copy,
          locale,
          items: displayedItems,
          isAdmin,
          isLoading,
          selectedId,
          sortBy,
          sortOrder,
          formattedTotal,
          page,
          totalPages,
        }}
        actions={{
          toggleSort,
          changePage: (nextPage) => update({ page: nextPage }, false),
          selectContract: setSelectedId,
        }}
      />

      <SuspiciousContractsDetailSheet
        view={{
          copy,
          locale,
          isAdmin,
          selectedId,
          contract: selectedContract,
          historyItems: historyData?.items,
          execution: executionData?.details,
          executionLoading,
        }}
        actions={{
          close: () => setSelectedId(null),
        }}
      />
    </Page>
  );
}
