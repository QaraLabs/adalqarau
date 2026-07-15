import { createFileRoute, useNavigate } from "@tanstack/react-router";
import { Check, Clock, ShieldAlert, TrendingUp } from "lucide-react";
import { useState } from "react";
import { z } from "zod";
import { Page } from "@/components/page-shell";
import {
  Card,
  CardContent,
  CardDescription,
  CardTitle,
} from "@/components/ui/card";
import { useContractSumIncreaseFaktTradeMethods } from "@/lib/api/indicators/contract-sum-increase";
import { IndicatorStatus } from "@/lib/api/proto";
import {
  ContractVerdict,
  IndicatorVerdict,
  useSetContractVerdict,
  useSuspiciousContractHistory,
  useSuspiciousContracts,
} from "@/lib/api/suspicious-contracts";
import type { SuspiciousContract } from "@/lib/api/suspicious-contracts";
import { Indicator, useCreateUnload } from "@/lib/api/unloads";
import { useAuth } from "@/lib/auth-context";
import { ALL_REGIONS, useRegionLabels } from "@/lib/bindings";
import { m } from "@/paraglide/messages.js";
import { getLocale } from "@/paraglide/runtime.js";
import type { VerdictDialogState } from "./-suspicious-contracts-verdict-dialog";
import type {
  QueueMode,
  SuspiciousContractsSearch,
  SuspiciousContractsSearchPatch,
} from "./-suspicious-contracts.model";
import { SuspiciousContractsDetailSheet } from "./-suspicious-contracts-detail-sheet";
import { SuspiciousContractsFilters } from "./-suspicious-contracts-filters";
import { SuspiciousContractsTable } from "./-suspicious-contracts-table";
import { SuspiciousContractsVerdictDialog } from "./-suspicious-contracts-verdict-dialog";
import { getSuspiciousContractsCopy } from "./-suspicious-contracts.copy";
import {
  CONTRACT_STATUS_OPTIONS,
  QUEUE_MODES,
  applySuspiciousContractsSearchPatch,
  buildVerdictPayload,
  filterQueueItems,
  getQueueModeConfig,
  isPendingReview,
} from "./-suspicious-contracts.model";
import { formatCount } from "./-suspicious-contracts.view-model";

export const Route = createFileRoute("/_auth/suspicious-contracts")({
  validateSearch: z.object({
    page: z.number().optional().catch(undefined),
    pageSize: z.number().optional().catch(undefined),
    regionId: z.number().optional().catch(undefined),
    riskLevel: z.coerce.string().optional(),
    minScore: z.coerce.string().optional(),
    fromDate: z.coerce.string().optional(),
    toDate: z.coerce.string().optional(),
    customerBin: z.coerce.string().optional(),
    supplierBin: z.coerce.string().optional(),
    sortBy: z.coerce.string().optional(),
    sortOrder: z.enum(["asc", "desc"]).optional(),
    contractStatus: z.coerce.string().optional(),
    faktTradeMethod: z.coerce.string().optional(),
    queueMode: z.enum(["risk", "review", "fresh", "amount"]).optional(),
  }),
  component: SuspiciousContractsPage,
});

const DEFAULT_UNLOAD_YEAR = new Date().getFullYear() - 1;

const contractVerdictByIndicatorStatus: Partial<
  Record<IndicatorStatus, ContractVerdict>
> = {
  [IndicatorStatus.IN_REVIEW]: ContractVerdict.IN_REVIEW,
  [IndicatorStatus.IN_PROGRESS]: ContractVerdict.IN_PROGRESS,
  [IndicatorStatus.DONE]: ContractVerdict.DONE,
  [IndicatorStatus.CANCELLED]: ContractVerdict.CANCELLED,
};

function getContractVerdictForIndicatorStatus(status: IndicatorStatus) {
  return contractVerdictByIndicatorStatus[status];
}

function SuspiciousContractsPage() {
  const { user, isViewer } = useAuth();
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
  const [verdictDialog, setVerdictDialog] = useState<VerdictDialogState>(null);
  const [verdictComment, setVerdictComment] = useState("");
  const [indicatorSelection, setIndicatorSelection] = useState<
    Record<string, boolean>
  >({});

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
  const selectedStatusIds = contractStatus
    ? (CONTRACT_STATUS_OPTIONS.find((option) => option.value === contractStatus)
        ?.statusIds ?? [])
    : [];

  const { data: methodsData } = useContractSumIncreaseFaktTradeMethods();
  const { data, isLoading, isFetching } = useSuspiciousContracts({
    page,
    pageSize,
    regionId,
    fromDate: fromDate || undefined,
    toDate: toDate || undefined,
    minScore: minScore ? Number(minScore) : undefined,
    riskLevel: riskLevel || undefined,
    customerBin: customerBin || undefined,
    supplierBin: supplierBin || undefined,
    sortBy,
    sortOrder,
    statusIds: selectedStatusIds.length ? [...selectedStatusIds] : undefined,
    faktTradeMethod: faktTradeMethod || undefined,
  });
  const { data: historyData } = useSuspiciousContractHistory(selectedId);
  const exportMutation = useCreateUnload();
  const setVerdictMutation = useSetContractVerdict();

  const items = data?.items ?? [];
  const meta = data?.meta;
  const total = meta ? Number(meta.total) : 0;
  const formattedTotal = formatCount(total, locale);
  const totalPages = meta ? Math.max(1, Math.ceil(total / pageSize)) : 1;
  const activeQueueMode = QUEUE_MODES.includes(queueMode) ? queueMode : "risk";
  const displayedItems = filterQueueItems(items, isViewer, activeQueueMode);
  const selectedContract = displayedItems.find(
    (contract) => contract.contractId === selectedId,
  );

  const avgScore = displayedItems.length
    ? Math.round(
        displayedItems.reduce((sum, contract) => sum + contract.score, 0) /
          displayedItems.length,
      )
    : null;
  const pendingReviewCount = items.filter(isPendingReview).length;
  const inProgressCount = items.filter(
    (contract) => contract.contractVerdict === ContractVerdict.IN_PROGRESS,
  ).length;
  const confirmedFeedbackCount = items.reduce(
    (sum, contract) =>
      sum +
      contract.indicatorFeedback.filter(
        (item) => item.verdict === IndicatorVerdict.CONFIRMED,
      ).length,
    0,
  );

  const yesterday = new Date();
  yesterday.setDate(yesterday.getDate() - 1);
  const yesterdayStr = yesterday.toISOString().slice(0, 10);
  const highPresetActive = riskLevel === "high";
  const score80PresetActive = minScore === "80";
  const new24PresetActive = fromDate === yesterdayStr;
  const hasActiveFilters =
    !!regionId ||
    !!fromDate ||
    !!toDate ||
    !!minScore ||
    !!riskLevel ||
    !!customerBin ||
    !!supplierBin ||
    !!contractStatus ||
    !!faktTradeMethod ||
    (!isViewer && activeQueueMode !== "risk");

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

  function openVerdictDialog(
    contract: SuspiciousContract,
    verdict: ContractVerdict,
  ) {
    const currentSelections = Object.fromEntries(
      contract.indicatorFeedback.map((item) => [
        item.indicatorId,
        item.verdict === IndicatorVerdict.CONFIRMED,
      ]),
    );
    const defaultSelections = Object.fromEntries(
      contract.factorBreakdowns
        .filter((factor) => factor.value > 0 || factor.contribution > 0)
        .map((factor) => [
          factor.factor,
          currentSelections[factor.factor] ?? verdict === ContractVerdict.DONE,
        ]),
    );

    setVerdictDialog({ contract, verdict });
    setVerdictComment(contract.verdictComment ?? "");
    setIndicatorSelection(defaultSelections);
  }

  async function updateContractStatus(
    contract: SuspiciousContract,
    status: number,
    comment?: string,
  ) {
    await setVerdictMutation.mutateAsync({
      contractId: contract.contractId,
      verdict: status,
      comment: comment?.trim() ?? "",
      indicatorVerdicts: [],
    });
  }

  function handleStatusChange(contract: SuspiciousContract, status: number) {
    if (
      status === IndicatorStatus.DONE ||
      status === IndicatorStatus.CANCELLED
    ) {
      const verdict = getContractVerdictForIndicatorStatus(status);
      if (verdict === undefined) return;
      openVerdictDialog(contract, verdict);
      return;
    }

    void updateContractStatus(contract, status);
  }

  function closeVerdictDialog() {
    setVerdictDialog(null);
    setVerdictComment("");
    setIndicatorSelection({});
  }

  async function submitVerdict() {
    if (!verdictDialog) return;
    await setVerdictMutation.mutateAsync(
      buildVerdictPayload(
        verdictDialog.contract,
        verdictDialog.verdict,
        verdictComment,
        indicatorSelection,
      ),
    );
    closeVerdictDialog();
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
        </div>
        <Page.Updating show={isFetching && !isLoading} />
      </Page.Header>

      <div className="grid min-w-0 gap-2 sm:grid-cols-2 xl:grid-cols-4">
        <Card className="min-w-0" size="sm">
          <CardContent>
            <div className="flex items-center justify-center gap-1.5">
              <ShieldAlert data-icon="inline-start" />
              <CardTitle>{pendingReviewCount}</CardTitle>
            </div>
            <CardDescription className="mt-1 text-center text-xs">
              {m.suspicious_contracts_in_queue()}
            </CardDescription>
          </CardContent>
        </Card>
        <Card className="min-w-0" size="sm">
          <CardContent>
            <div className="flex items-center justify-center gap-1.5">
              <Clock data-icon="inline-start" />
              <CardTitle>{inProgressCount}</CardTitle>
            </div>
            <CardDescription className="mt-1 text-center text-xs">
              {m.suspicious_contracts_in_progress()}
            </CardDescription>
          </CardContent>
        </Card>
        <Card className="min-w-0" size="sm">
          <CardContent>
            <div className="flex items-center justify-center gap-1.5">
              <Check data-icon="inline-start" />
              <CardTitle>{confirmedFeedbackCount}</CardTitle>
            </div>
            <CardDescription className="mt-1 text-center text-xs">
              {m.suspicious_contracts_confirmed_factors_short()}
            </CardDescription>
          </CardContent>
        </Card>
        <Card className="min-w-0" size="sm">
          <CardContent>
            <div className="flex items-center justify-center gap-1.5">
              <TrendingUp data-icon="inline-start" />
              <CardTitle>{avgScore ?? "-"}</CardTitle>
            </div>
            <CardDescription className="mt-1 text-center text-xs">
              {m.suspicious_contracts_average_score_on_page()}
            </CardDescription>
          </CardContent>
        </Card>
      </div>

      <SuspiciousContractsFilters
        view={{
          copy,
          isViewer,
          accessibleRegions,
          regionLabels,
          activeQueueMode,
          regionId,
          riskLevel,
          minScore,
          fromDate,
          toDate,
          customerBin,
          supplierBin,
          contractStatus,
          faktTradeMethod,
          pageSize,
          tradeMethods: methodsData?.faktTradeMethods ?? [],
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
                isFetchAll: true,
                year: DEFAULT_UNLOAD_YEAR,
              },
            }),
        }}
      />

      <SuspiciousContractsTable
        view={{
          copy,
          locale,
          items: displayedItems,
          isLoading,
          isViewer,
          mutationPending: setVerdictMutation.isPending,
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
          changeStatus: handleStatusChange,
        }}
      />

      <SuspiciousContractsDetailSheet
        view={{
          copy,
          locale,
          selectedId,
          contract: selectedContract,
          historyItems: historyData?.items,
          isViewer,
          mutationPending: setVerdictMutation.isPending,
        }}
        actions={{
          close: () => setSelectedId(null),
          changeStatus: handleStatusChange,
        }}
      />

      <SuspiciousContractsVerdictDialog
        view={{
          copy,
          dialog: verdictDialog,
          comment: verdictComment,
          indicatorSelection,
          isPending: setVerdictMutation.isPending,
        }}
        actions={{
          close: closeVerdictDialog,
          setComment: setVerdictComment,
          setIndicatorSelected: (indicator, selected) =>
            setIndicatorSelection((previous) => ({
              ...previous,
              [indicator]: selected,
            })),
          submit: () => void submitVerdict(),
        }}
      />
    </Page>
  );
}
