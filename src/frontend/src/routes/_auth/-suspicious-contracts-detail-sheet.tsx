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
import type {
  ContractExecutionDetails,
  SuspiciousContract,
} from "@/lib/api/suspicious-contracts";
import {
  formatCurrency,
  formatDateTime,
  formatNumber,
  formatRelativeTime,
  timestampToDate,
} from "@/lib/formatters";
import { createContractURL } from "@/lib/goszakup";
import type { Locale } from "@/lib/locale";
import { m } from "@/paraglide/messages.js";
import type { SuspiciousContractsCopy } from "./-suspicious-contracts.copy";
import {
  customerName,
  formatContribution,
  getActiveFactors,
  getFactorLabel,
  getUnavailableFactors,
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
    algorithmVersion: number;
  }>;
  execution?: ContractExecutionDetails;
  executionLoading: boolean;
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
    execution,
    executionLoading,
  } = view;
  if (!selectedContract) {
    return null;
  }

  const riskInfo = getRiskInfo(selectedContract.riskLevel, copy);
  const scoreUnknown = selectedContract.riskLevel.toLowerCase() === "unknown";
  const activeFactors = getActiveFactors(selectedContract, isAdmin);
  const unavailableFactors = getUnavailableFactors(selectedContract, isAdmin);
  const displayedFactors = [...activeFactors, ...unavailableFactors];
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
            {copy.riskEvaluation}: {scoreUnknown ? "—" : selectedContract.score}{" "}
            · {riskInfo.label}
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
                  {scoreUnknown ? "—" : selectedContract.score}
                </p>
              </div>
              <RiskBadge tone={riskInfo.tone}>{riskInfo.label}</RiskBadge>
            </div>
            {!scoreUnknown && <RiskProgress value={selectedContract.score} />}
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

          <ExecutionSection
            details={execution}
            loading={executionLoading}
            locale={locale}
            copy={copy}
          />

          <section
            aria-labelledby="factor-title"
            className="flex flex-col gap-3"
          >
            <h3 id="factor-title" className="text-sm font-medium">
              {copy.riskFactorBreakdown}
            </h3>
            {displayedFactors.length ? (
              <div className="divide-y">
                {displayedFactors.map((factor) => (
                  <div
                    key={factor.factor}
                    className="flex min-w-0 items-start justify-between gap-4 py-3 first:pt-0 last:pb-0"
                  >
                    <div className="min-w-0">
                      <p className="text-sm font-medium break-words">
                        {getFactorLabel(factor.factor, copy)}
                      </p>
                      <p className="text-xs text-muted-foreground">
                        {factor.available === false
                          ? copy.factorUnavailable
                          : `${copy.value(factor.value)} · ${copy.weight(`${(factor.weight * 100).toFixed(0)}%`)}`}
                      </p>
                    </div>
                    {factor.available !== false && (
                      <span className="shrink-0 text-sm font-medium tabular-nums">
                        {copy.contribution(
                          formatContribution(factor.contribution),
                        )}
                      </span>
                    )}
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
                          {group.riskLevel.toLowerCase() === "unknown"
                            ? "—"
                            : group.score}
                        </span>
                        <RiskBadge tone={groupRisk.tone}>
                          {groupRisk.label}
                        </RiskBadge>
                      </div>
                      <div className="text-right text-xs text-muted-foreground">
                        {group.algorithmVersion > 0 && (
                          <div>
                            {m.suspicious_contracts_score_version({
                              version: group.algorithmVersion,
                            })}
                          </div>
                        )}
                        <div>
                          {group.from === group.to
                            ? group.from
                            : `${group.to} — ${group.from}`}
                        </div>
                      </div>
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

function ExecutionSection({
  details,
  loading,
  locale,
  copy,
}: {
  details?: ContractExecutionDetails;
  loading: boolean;
  locale: Locale;
  copy: SuspiciousContractsCopy;
}) {
  const labels = copy.execution;
  if (loading) {
    return (
      <section aria-labelledby="execution-title">
        <h3 id="execution-title" className="text-sm font-medium">
          {labels.title}
        </h3>
        <p className="mt-2 text-sm text-muted-foreground">{labels.loading}</p>
      </section>
    );
  }
  if (!details) return null;

  const localized = (primary: string, kk: string) =>
    locale === "kk" ? kk || primary : primary || kk;
  const amount = (value: number, currency = details.currency) =>
    `${formatNumber(value)} ${currency || "KZT"}`;
  const amendments = details.amendments.filter(
    (amendment) => amendment.parentId > 0n,
  );

  return (
    <section
      aria-labelledby="execution-title"
      className="flex flex-col gap-4 border-t pt-5"
    >
      <div className="flex items-center justify-between gap-3">
        <h3 id="execution-title" className="text-sm font-medium">
          {labels.title}
        </h3>
        {details.deleted ? (
          <span className="text-xs font-medium text-destructive">
            {labels.deleted}
          </span>
        ) : null}
      </div>

      <dl className="grid grid-cols-2 gap-x-4 gap-y-4">
        <Info label={labels.status}>
          {localized(details.statusName, details.statusNameKk) ||
            `#${String(details.statusId)}`}
        </Info>
        <Info label={labels.actualSum}>{amount(details.actualSum)}</Info>
        {details.cancellationBasisId > 0n ? (
          <Info label={labels.cancellationBasis} className="col-span-2">
            {localized(
              details.cancellationBasis,
              details.cancellationBasisKk,
            ) || `#${String(details.cancellationBasisId)}`}
          </Info>
        ) : null}
        <Info label={labels.currency}>
          {details.currency || "KZT"}
          {details.exchangeRate > 0
            ? ` · ${formatNumber(details.exchangeRate)}`
            : ""}
        </Info>
        <Info label={labels.signed}>{formatDateTime(details.signedAt)}</Info>
        <Info label={labels.electronicEnd}>
          {formatDateTime(details.electronicEndAt)}
        </Info>
        <Info label={labels.planned}>
          {formatDateTime(details.plannedExecutionAt)}
        </Info>
        <Info label={labels.actual}>
          {formatDateTime(details.actualExecutionAt)}
        </Info>
        <Info label={labels.ended}>{formatDateTime(details.endedAt)}</Info>
      </dl>

      <div>
        <h4 className="text-sm font-medium">{labels.timeline}</h4>
        {details.events.length ? (
          <ol className="mt-2 divide-y">
            {details.events.map((event, index) => (
              <li
                key={`${event.type}-${String(event.sourceId)}-${String(event.contractId)}-${index}`}
                className="py-3 first:pt-0 last:pb-0"
              >
                <div className="flex items-start justify-between gap-3">
                  <div className="min-w-0">
                    <p className="text-sm font-medium">
                      {event.type === "payment" ? labels.payment : labels.act}
                      {event.number ? ` № ${event.number}` : ""}
                    </p>
                    <p className="text-xs text-muted-foreground">
                      {formatDateTime(event.date)} · #{String(event.contractId)}
                    </p>
                  </div>
                  {event.amount > 0 ? (
                    <span className="shrink-0 text-sm tabular-nums">
                      {amount(event.amount, event.currency)}
                    </span>
                  ) : null}
                </div>
                <div className="mt-1 flex flex-wrap gap-x-3 text-xs text-muted-foreground">
                  {event.statusName || event.statusNameKk ? (
                    <span>
                      {localized(event.statusName, event.statusNameKk)}
                    </span>
                  ) : null}
                  {event.revoked ? <span>{labels.revoked}</span> : null}
                  {event.overdueDays > 0 ? (
                    <span>{labels.overdue(event.overdueDays)}</span>
                  ) : null}
                  {event.fineSum > 0 ? (
                    <span>{labels.fine(amount(event.fineSum))}</span>
                  ) : null}
                </div>
              </li>
            ))}
          </ol>
        ) : (
          <p className="mt-2 text-sm text-muted-foreground">
            {labels.noEvents}
          </p>
        )}
      </div>

      <div>
        <h4 className="text-sm font-medium">{labels.amendments}</h4>
        {amendments.length ? (
          <ol className="mt-2 divide-y">
            {amendments.map((amendment) => (
              <li
                key={String(amendment.contractId)}
                className="flex items-start justify-between gap-3 py-3 first:pt-0 last:pb-0"
              >
                <a
                  href={createContractURL(amendment.contractId)}
                  target="_blank"
                  rel="noopener noreferrer"
                  className="inline-flex min-w-0 items-center gap-1 text-sm text-sky-600 hover:underline dark:text-sky-400"
                >
                  #{String(amendment.contractId)}
                  <ExternalLink data-icon="inline-end" />
                </a>
                <div className="text-right text-xs text-muted-foreground">
                  <p>{amount(amendment.contractSum)}</p>
                  <p>
                    {formatDateTime(amendment.signedAt || amendment.updatedAt)}
                  </p>
                </div>
              </li>
            ))}
          </ol>
        ) : (
          <p className="mt-2 text-sm text-muted-foreground">
            {labels.noAmendments}
          </p>
        )}
      </div>
    </section>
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
