import type { ReactNode } from "react";
import { Link } from "@tanstack/react-router";
import { ExternalLink } from "lucide-react";
import { ContractSumIncreaseHistoryDialog } from "@/components/indicators/contract-sum-increase-history-dialog";
import { RiskBadge, RiskProgress } from "@/components/risk-badge";
import {
  Sheet,
  SheetContent,
  SheetDescription,
  SheetHeader,
  SheetTitle,
} from "@/components/ui/sheet";
import type { SuspiciousContract } from "@/lib/api/suspicious-contracts";
import {
  formatCurrency,
  formatRelativeTime,
  timestampToDate,
} from "@/lib/formatters";
import { createContractURL } from "@/lib/goszakup";
import type { Locale } from "@/lib/locale";
import type { SuspiciousContractsCopy } from "./-suspicious-contracts.copy";
import {
  customerName,
  formatContribution,
  getActiveFactors,
  getFactorLabel,
  getRiskInfo,
  groupScoreHistory,
  participantSupplierName,
  supplierName,
} from "./-suspicious-contracts.view-model";

export type SuspiciousContractsDetailViewModel = {
  copy: SuspiciousContractsCopy;
  locale: Locale;
  selectedId: bigint | null;
  isAdmin: boolean;
  contract?: SuspiciousContract;
  historyItems?: Array<{
    score: number;
    riskLevel: string;
    calculatedAt?: unknown;
  }>;
};

type SuspiciousContractsDetailActions = {
  close: () => void;
};

export function SuspiciousContractsDetailSheet({
  view,
  actions,
}: {
  view: SuspiciousContractsDetailViewModel;
  actions: SuspiciousContractsDetailActions;
}) {
  const {
    copy,
    locale,
    selectedId,
    isAdmin,
    contract: selectedContract,
    historyItems,
  } = view;
  if (!selectedContract) {
    return null;
  }

  const riskInfo = getRiskInfo(selectedContract.riskLevel, copy);
  const activeFactors = getActiveFactors(selectedContract, isAdmin);
  const hasDumpingEarlyIncrease = activeFactors.some(
    (factor) => factor.factor === "dumping_early_sum_increase",
  );

  return (
    <Sheet
      open={!!selectedId}
      onOpenChange={(open) => !open && actions.close()}
    >
      <SheetContent
        className="w-full overflow-hidden p-0 sm:max-w-xl"
        onCloseAutoFocus={(event) => {
          event.preventDefault();
          document
            .querySelector<HTMLButtonElement>(
              `[data-contract-details-trigger="${selectedContract.contractId}"]`,
            )
            ?.focus();
        }}
      >
        <SheetHeader className="sticky top-0 border-b bg-popover p-4 pr-14">
          <SheetTitle>{copy.contractDetails}</SheetTitle>
          <SheetDescription className="sr-only">
            {copy.riskEvaluation}: {selectedContract.score} · {riskInfo.label}
          </SheetDescription>
        </SheetHeader>

        <div className="flex min-h-0 flex-1 flex-col gap-6 overflow-y-auto px-4 py-5 sm:px-6">
          <section
            aria-labelledby="risk-summary-title"
            className="flex flex-col gap-3"
          >
            <div className="flex items-start justify-between gap-4">
              <div className="min-w-0">
                <h3 id="risk-summary-title" className="text-sm font-medium">
                  {copy.riskEvaluation}
                </h3>
                <p className="text-3xl font-semibold tabular-nums">
                  {selectedContract.score}
                </p>
              </div>
              <RiskBadge tone={riskInfo.tone}>{riskInfo.label}</RiskBadge>
            </div>
            <RiskProgress value={selectedContract.score} />
          </section>

          {selectedContract.topReasons.length > 0 ? (
            <section
              aria-labelledby="reasons-title"
              className="flex flex-col gap-3"
            >
              <div className="flex items-center justify-between gap-3">
                <h3 id="reasons-title" className="text-sm font-medium">
                  {copy.mainRisks}
                </h3>
                {hasDumpingEarlyIncrease ? (
                  <ContractSumIncreaseHistoryDialog
                    rootContractId={selectedContract.contractId}
                  />
                ) : null}
              </div>
              <ul className="list-disc space-y-1 pl-5 text-sm text-muted-foreground">
                {selectedContract.topReasons.map((reason) => (
                  <li key={reason}>{reason}</li>
                ))}
              </ul>
            </section>
          ) : null}

          <section
            aria-labelledby="contract-info-title"
            className="flex flex-col gap-3"
          >
            <h3 id="contract-info-title" className="text-sm font-medium">
              {copy.contractDetails}
            </h3>
            <dl className="grid grid-cols-2 gap-x-4 gap-y-4">
              <Info label={copy.contractNumber}>
                <a
                  href={createContractURL(selectedContract.contractId)}
                  target="_blank"
                  rel="noopener noreferrer"
                  className="inline-flex max-w-full items-center gap-1 font-mono text-xs break-all text-sky-600 underline-offset-4 hover:underline dark:text-sky-400"
                >
                  {selectedContract.contractNumber ||
                    String(selectedContract.contractId)}
                  <ExternalLink data-icon="inline-end" />
                </a>
              </Info>
              <Info label={copy.contractSum}>
                {selectedContract.contractSum
                  ? formatCurrency(selectedContract.contractSum)
                  : "—"}
              </Info>
              <Info label={copy.updated}>
                {formatRelativeTime(
                  timestampToDate(selectedContract.lastUpdateDate),
                )}
              </Info>
              <Info label={copy.customer} className="col-span-2">
                <CompanyLink
                  bin={selectedContract.customerBin}
                  name={customerName(selectedContract, locale)}
                />
              </Info>
              <Info label={copy.supplier} className="col-span-2">
                <CompanyLink
                  bin={selectedContract.supplierBin}
                  name={supplierName(selectedContract, locale)}
                />
              </Info>
            </dl>
          </section>

          <section
            aria-labelledby="factor-title"
            className="flex flex-col gap-3"
          >
            <h3 id="factor-title" className="text-sm font-medium">
              {copy.riskFactorBreakdown}
            </h3>
            {activeFactors.length ? (
              <div className="divide-y">
                {activeFactors.map((factor) => (
                  <div
                    key={factor.factor}
                    className="flex min-w-0 items-start justify-between gap-4 py-3 first:pt-0 last:pb-0"
                  >
                    <div className="min-w-0">
                      <p className="text-sm font-medium break-words">
                        {getFactorLabel(factor.factor, copy)}
                      </p>
                      <p className="text-xs text-muted-foreground">
                        {copy.value(factor.value)} ·{" "}
                        {copy.weight(`${(factor.weight * 100).toFixed(0)}%`)}
                      </p>
                    </div>
                    <span className="shrink-0 text-sm font-medium tabular-nums">
                      {copy.contribution(
                        formatContribution(factor.contribution),
                      )}
                    </span>
                  </div>
                ))}
              </div>
            ) : (
              <p className="text-sm text-muted-foreground">
                {copy.noActiveFactors}
              </p>
            )}
          </section>

          <section
            aria-labelledby="participants-title"
            className="flex flex-col gap-3"
          >
            <h3 id="participants-title" className="text-sm font-medium">
              {copy.procurementParticipants}
              {selectedContract.participants.length > 0
                ? ` · ${selectedContract.participants.length}`
                : ""}
            </h3>
            {selectedContract.participants.length ? (
              <ul className="divide-y">
                {selectedContract.participants.map((participant) => (
                  <li
                    key={`${participant.supplierBin}-${String(participant.supplierPid)}`}
                    className="min-w-0 py-3 first:pt-0 last:pb-0"
                  >
                    <CompanyLink
                      bin={participant.supplierBin}
                      name={participantSupplierName(participant, locale)}
                    />
                  </li>
                ))}
              </ul>
            ) : (
              <p className="text-sm text-muted-foreground">
                {copy.noParticipantData}
              </p>
            )}
          </section>

          {historyItems && historyItems.length > 0 ? (
            <section
              aria-labelledby="history-title"
              className="flex flex-col gap-3"
            >
              <h3 id="history-title" className="text-sm font-medium">
                {copy.scoreHistory}
              </h3>
              <div className="divide-y">
                {groupScoreHistory(historyItems).map((group, index) => {
                  const groupRisk = getRiskInfo(group.riskLevel, copy);
                  return (
                    <div
                      key={index}
                      className="flex items-center justify-between gap-4 py-3 first:pt-0 last:pb-0"
                    >
                      <div className="flex items-center gap-2">
                        <span className="font-medium tabular-nums">
                          {group.score}
                        </span>
                        <RiskBadge tone={groupRisk.tone}>
                          {groupRisk.label}
                        </RiskBadge>
                      </div>
                      <span className="text-right text-xs text-muted-foreground">
                        {group.from === group.to
                          ? group.from
                          : `${group.to} — ${group.from}`}
                      </span>
                    </div>
                  );
                })}
              </div>
            </section>
          ) : null}
        </div>
      </SheetContent>
    </Sheet>
  );
}

function Info({
  label,
  className,
  children,
}: {
  label: string;
  className?: string;
  children: ReactNode;
}) {
  return (
    <div className={className}>
      <dt className="text-xs text-muted-foreground">{label}</dt>
      <dd className="mt-1 min-w-0 text-sm font-medium break-words">
        {children}
      </dd>
    </div>
  );
}

function CompanyLink({ bin, name }: { bin: string; name: string }) {
  return bin ? (
    <Link
      to="/indicators/company-search"
      search={{ bin }}
      className="block min-w-0 text-sm break-words text-sky-600 underline-offset-4 hover:underline dark:text-sky-400"
    >
      {name ? `${name} (${bin})` : bin}
    </Link>
  ) : (
    "—"
  );
}
