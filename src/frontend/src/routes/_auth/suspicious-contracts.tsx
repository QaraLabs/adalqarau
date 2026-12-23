import { createFileRoute, useNavigate } from "@tanstack/react-router";
import { useState } from "react";
import { RetryableErrorState } from "@/components/data-state";
import { Page } from "@/components/page-shell";
import { Alert, AlertDescription } from "@/components/ui/alert";
import { Button } from "@/components/ui/button";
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
import { pageHead } from "@/lib/page-title";
import { m } from "@/paraglide/messages.js";
import { getLocale } from "@/paraglide/runtime.js";
import type {
  QueueMode,
  SuspiciousContractsSearch,
  SuspiciousContractsSearchPatch,
} from "./-suspicious-contracts.model";
import { SuspiciousContractsDetailDialog } from "./-suspicious-contracts-detail-dialog";
import { SuspiciousContractsFilters } from "./-suspicious-contracts-filters";
import { SuspiciousContractsMetaStatus } from "./-suspicious-contracts-meta-status";
import { SuspiciousContractsTable } from "./-suspicious-contracts-table";
import { getSuspiciousContractsCopy } from "./-suspicious-contracts.copy";
import {
  getQueueModeConfig,
  applySuspiciousContractsSearchPatch,
  buildSuspiciousContractsDateStatusFilters,
  buildSuspiciousContractsExportRequest,
  suspiciousContractsSearchSchema,
} from "./-suspicious-contracts.model";
import { formatCount } from "./-suspicious-contracts.view-model";

export const Route = createFileRoute("/_auth/suspicious-contracts")({
  validateSearch: suspiciousContractsSearchSchema,
  staticData: { wide: true },
  head: () => pageHead(m.common_suspicious_contracts()),
  component: SuspiciousContractsPage,
});

function parseScore(value: string) {
  if (!value) return undefined;
  const score = Number(value);
  return Number.isFinite(score) ? score : undefined;
}

function SuspiciousContractsPage() {
  const { user } = useAuth();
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
    contractStatus = "",
    customerBin = "",
    supplierBin = "",
    sortBy = "score",
    sortOrder = "desc",
    faktTradeMethod,
    queueMode = "risk",
    contract,
  } = Route.useSearch();

  const selectedId = contract ? BigInt(contract) : null;
  const [copied, setCopied] = useState(false);

  function update(updates: SuspiciousContractsSearchPatch, resetPage = true) {
    void navigate({
      search: (prev: SuspiciousContractsSearch) =>
        applySuspiciousContractsSearchPatch(prev, updates, resetPage),
    });
  }

  // The detail dialog opens over the list, so the list keeps its scroll
  // position instead of jumping to the top behind the dialog.
  function selectContract(id: bigint | null) {
    void navigate({
      search: (prev: SuspiciousContractsSearch) =>
        applySuspiciousContractsSearchPatch(
          prev,
          { contract: id === null ? undefined : String(id) },
          false,
        ),
      resetScroll: false,
    });
  }

  const userRegions: number[] = user?.regions ?? [];
  const hasAllRegions = !userRegions.length || userRegions.includes(0);
  const accessibleRegions: number[] = hasAllRegions
    ? ALL_REGIONS
    : userRegions.filter((region) => region !== 0);
  const { data: filterOptionsData } = useSuspiciousContractsFilterOptions();
  const minRiskScore = parseScore(minScore);
  const maxRiskScore = parseScore(maxScore);
  // A reversed score range cannot match any contract, so it shows an empty
  // result instead of sending a request the server rejects.
  const scoreRangeValid =
    minRiskScore === undefined ||
    maxRiskScore === undefined ||
    minRiskScore <= maxRiskScore;
  const listRequest = scoreRangeValid
    ? {
        pagination: { page, limit: pageSize },
        commonFilters: {
          regions: regionId ? [regionId] : [],
          tradeMethods: faktTradeMethod ? [faktTradeMethod] : [],
          search: {
            customerBin: customerBin || undefined,
            supplierBin: supplierBin || undefined,
          },
        },
        priorityLevel: riskLevel,
        ...buildSuspiciousContractsDateStatusFilters(
          fromDate,
          toDate,
          contractStatus,
        ),
        minRiskScore,
        maxRiskScore,
        sort: {
          sortField: sortBy,
          indicator: SortIndicator.ALL,
          sortOrder: sortOrder === "asc" ? SortOrder.ASC : SortOrder.DESC,
        },
      }
    : null;
  const listQuery = useSuspiciousContracts(listRequest);
  const { data, isFetching } = listQuery;
  const isLoading = listQuery.isLoading;
  const historyQuery = useSuspiciousContractHistory(selectedId);
  const executionQuery = useContractExecutionDetails(selectedId);
  const exportMutation = useCreateUnload();

  const items = listRequest ? (data?.items ?? []) : [];
  const meta = listRequest ? data?.meta : undefined;
  const total = meta ? Number(meta.total) : 0;
  const formattedTotal = formatCount(total, locale);
  const totalPages = meta ? Math.max(1, Math.ceil(total / pageSize)) : 1;
  const selectedContract = items.find((item) => item.contractId === selectedId);
  const linkedContractMissing =
    selectedId !== null && !!data && !isFetching && !selectedContract;

  const hasActiveFilters =
    !!regionId ||
    !!minScore ||
    !!maxScore ||
    !!riskLevel ||
    !!fromDate ||
    !!toDate ||
    !!contractStatus ||
    !!customerBin ||
    !!supplierBin ||
    !!faktTradeMethod ||
    queueMode !== "risk";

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
        <Page.Intro>
          <Page.Heading>{m.suspicious_contracts_title()}</Page.Heading>
          <Page.Description>
            <p>{copy.preventiveControlDescription}</p>
            <p aria-live="polite" className="font-medium text-foreground">
              {meta || !listRequest ? copy.subtitle(formattedTotal) : null}
            </p>
          </Page.Description>
          <SuspiciousContractsMetaStatus meta={meta} />
        </Page.Intro>
        <Page.Updating show={isFetching && !isLoading} />
      </Page.Header>

      <SuspiciousContractsFilters
        view={{
          copy,
          accessibleRegions,
          regionLabels,
          activeQueueMode: queueMode,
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
          hasActiveFilters,
          copied,
          exportPending: exportMutation.isPending,
        }}
        actions={{
          update,
          applyQueueMode,
          clearFilters,
          copyLink: () => void copyLink(),
          requestExport: () => {
            if (!listRequest) return;
            exportMutation.mutate({
              indicator: Indicator.SUSPICIOUS_CONTRACTS,
              author: user?.username ?? "",
              request: buildSuspiciousContractsExportRequest(listRequest),
            });
          },
        }}
      />

      {listQuery.isError ? (
        <RetryableErrorState
          title={m.route_error_description()}
          onRetry={() => void listQuery.refetch()}
        />
      ) : null}

      {linkedContractMissing ? (
        <Alert>
          <AlertDescription className="flex flex-wrap items-center justify-between gap-3">
            <span>{copy.linkedContractMissing(String(selectedId))}</span>
            <Button
              type="button"
              variant="outline"
              size="sm"
              onClick={() => selectContract(null)}
            >
              {copy.close}
            </Button>
          </AlertDescription>
        </Alert>
      ) : null}

      {listQuery.isError && !data ? null : (
        <SuspiciousContractsTable
          view={{
            copy,
            locale,
            items,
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
            changePage: (nextPage) => update({ page: nextPage }),
            selectContract,
          }}
        />
      )}

      <SuspiciousContractsDetailDialog
        view={{
          copy,
          locale,
          selectedId,
          contract: selectedContract,
          historyItems: historyQuery.data?.items,
          historyFailed: historyQuery.isError,
          execution: executionQuery.data?.details,
          executionLoading: executionQuery.isLoading,
          executionFailed: executionQuery.isError,
        }}
        actions={{
          close: () => selectContract(null),
          retryHistory: () => void historyQuery.refetch(),
          retryExecution: () => void executionQuery.refetch(),
        }}
      />
    </Page>
  );
}
