import type { ReactNode } from "react";
import { ExternalLink } from "lucide-react";
import { RetryableErrorState } from "@/components/data-state";
import { OrganizationLink } from "@/components/indicators/company-link";
import { ContractSumIncreaseHistoryDialog } from "@/components/indicators/contract-sum-increase-history-dialog";
import { RiskBadge } from "@/components/risk-badge";
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog";
import type {
  ContractExecutionDetails,
  SuspiciousContract,
} from "@/lib/api/suspicious-contracts";
import {
  formatCurrency,
  formatDateTime,
  formatDecimal,
  formatNumber,
  formatRelativeTime,
  timestampToDate,
} from "@/lib/formatters";
import { createContractURL } from "@/lib/goszakup";
import type { Locale } from "@/lib/locale";
import type {
  ExplainedScoreFactor,
  FactorCounterfactual,
} from "@/lib/score-explanation";
import {
  explainScore,
  factorCounterfactuals,
  formatSignedPoints,
} from "@/lib/score-explanation";
import { cn } from "@/lib/utils";
import { m } from "@/paraglide/messages.js";
import type { SuspiciousContractsCopy } from "./-suspicious-contracts.copy";
import { ScoreComposition, segmentShade } from "./-score-composition";
import {
  customerName,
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
  contract?: SuspiciousContract;
  historyItems?: Array<{
    score: number;
    riskLevel: string;
    calculatedAt?: unknown;
    algorithmVersion: number;
  }>;
  execution?: ContractExecutionDetails;
  historyFailed: boolean;
  executionLoading: boolean;
  executionFailed: boolean;
};

type SuspiciousContractsDetailActions = {
  close: () => void;
  retryHistory: () => void;
  retryExecution: () => void;
};

export function SuspiciousContractsDetailDialog({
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
    contract: selectedContract,
    historyItems,
    execution,
    historyFailed,
    executionLoading,
    executionFailed,
  } = view;
  if (!selectedContract) {
    return null;
  }

  const riskInfo = getRiskInfo(selectedContract.riskLevel, copy);
  const scoreUnknown = selectedContract.riskLevel.toLowerCase() === "unknown";
  const explanation = explainScore(
    selectedContract.factorBreakdowns,
    selectedContract.score,
  );
  // Price deviation is not evaluated for most contracts, so listing it as
  // unavailable on every contract would only add noise.
  const factors = explanation.factors.filter(
    (factor) =>
      !(factor.status === "unavailable" && factor.factor === "price_deviation"),
  );
  const counterfactuals = new Map(
    factorCounterfactuals(explanation).map((item) => [item.factor, item]),
  );
  // Shade index of each factor's bar segment, so a row's swatch matches it.
  const segmentIndex = new Map(
    explanation.factors
      .filter((factor) => factor.status === "contributing")
      .map((factor, index) => [factor.factor, index]),
  );
  const hasDumpingEarlyIncrease = factors.some(
    (factor) =>
      factor.factor === "dumping_early_sum_increase" &&
      factor.status === "contributing",
  );

  return (
    <Dialog
      open={!!selectedId}
      onOpenChange={(open) => !open && actions.close()}
    >
      <DialogContent
        className="grid max-h-[90dvh] grid-rows-[auto_minmax(0,1fr)] gap-0 overflow-hidden p-0 sm:max-w-5xl"
        onCloseAutoFocus={(event) => {
          event.preventDefault();
          document
            .querySelector<HTMLButtonElement>(
              `[data-contract-details-trigger="${selectedContract.contractId}"]`,
            )
            ?.focus();
        }}
      >
        <DialogHeader className="border-b px-6 py-4 pr-14">
          <DialogTitle>{copy.contractDetails}</DialogTitle>
          <DialogDescription className="sr-only">
            {copy.riskEvaluation}: {scoreUnknown ? "—" : selectedContract.score}{" "}
            · {riskInfo.label}
          </DialogDescription>
        </DialogHeader>

        {/* Two columns on wide screens: why the contract scored on the left,
            the contract itself on the right. They stack on narrow screens. */}
        <div className="grid min-h-0 gap-x-10 gap-y-6 overflow-y-auto px-6 py-6 lg:grid-cols-2">
          <div className="flex min-w-0 flex-col gap-6">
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
              <p className="text-xs text-muted-foreground">
                {copy.preventiveControlDescription}
              </p>
            </section>

            <section
              aria-labelledby="factor-title"
              className="flex flex-col gap-3"
            >
              <h3 id="factor-title" className="text-sm font-medium">
                {copy.riskFactorBreakdown}
              </h3>
              {scoreUnknown ? null : (
                <ScoreComposition explanation={explanation} copy={copy} />
              )}
              {factors.length ? (
                <ul className="divide-y">
                  {factors.map((factor) => (
                    <FactorRow
                      key={factor.factor}
                      factor={factor}
                      counterfactual={counterfactuals.get(factor.factor)}
                      shadeIndex={segmentIndex.get(factor.factor)}
                      copy={copy}
                    />
                  ))}
                </ul>
              ) : (
                <p className="text-sm text-muted-foreground">
                  {copy.noActiveFactors}
                </p>
              )}
              {scoreUnknown ? null : (
                <dl className="flex flex-col gap-2 border-t pt-3 text-sm">
                  <TotalRow
                    label={copy.listedTotal}
                    value={formatDecimal(explanation.listedTotal, 1)}
                  />
                  {explanation.unlisted !== 0 ? (
                    <TotalRow
                      label={copy.unlistedTotal}
                      value={formatSignedPoints(explanation.unlisted)}
                    />
                  ) : null}
                  <TotalRow
                    label={copy.riskScore}
                    value={String(explanation.score)}
                    strong
                  />
                </dl>
              )}
              <p className="text-xs text-muted-foreground">
                {copy.factorMethod}
              </p>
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
          </div>
          <div className="flex min-w-0 flex-col gap-6">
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
                    className="inline-flex max-w-full items-center gap-1 font-mono text-xs break-all text-link"
                  >
                    {selectedContract.contractNumber ||
                      String(selectedContract.contractId)}
                    <ExternalLink className="size-3 shrink-0 opacity-60" />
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
              failed={executionFailed}
              onRetry={actions.retryExecution}
              locale={locale}
              copy={copy}
            />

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
            ) : historyFailed ? (
              <section aria-labelledby="history-title" className="space-y-3">
                <h3 id="history-title" className="text-sm font-medium">
                  {copy.scoreHistory}
                </h3>
                <RetryableErrorState
                  title={m.admin_load_error()}
                  onRetry={actions.retryHistory}
                />
              </section>
            ) : null}
          </div>
        </div>
      </DialogContent>
    </Dialog>
  );
}

function ExecutionSection({
  details,
  loading,
  failed,
  onRetry,
  locale,
  copy,
}: {
  details?: ContractExecutionDetails;
  loading: boolean;
  failed: boolean;
  onRetry: () => void;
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
  if (failed && !details) {
    return (
      <section aria-labelledby="execution-title" className="space-y-3">
        <h3 id="execution-title" className="text-sm font-medium">
          {labels.title}
        </h3>
        <RetryableErrorState
          title={m.admin_load_error()}
          onRetry={onRetry}
        />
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
                  className="inline-flex min-w-0 items-center gap-1 text-sm text-link"
                >
                  #{String(amendment.contractId)}
                  <ExternalLink className="size-3 shrink-0 opacity-60" />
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

function FactorRow({
  factor,
  counterfactual,
  shadeIndex,
  copy,
}: {
  factor: ExplainedScoreFactor;
  counterfactual: FactorCounterfactual | undefined;
  shadeIndex: number | undefined;
  copy: SuspiciousContractsCopy;
}) {
  const weight = copy.weight(`${(factor.weight * 100).toFixed(0)}%`);
  const detail =
    factor.status === "contributing"
      ? `${copy.value(factor.value)} · ${weight}`
      : factor.status === "no_signal"
        ? `${copy.factorNoSignal} · ${weight}`
        : factor.status === "unavailable"
          ? copy.factorUnavailable
          : copy.factorNotCounted;

  return (
    <li
      className="flex min-w-0 items-start justify-between gap-4 py-3 first:pt-0 last:pb-0"
      data-factor-status={factor.status}
    >
      <div className="flex min-w-0 items-start gap-2">
        <span
          aria-hidden="true"
          className={cn(
            "mt-1.5 size-2 shrink-0 rounded-[2px]",
            shadeIndex === undefined
              ? "bg-transparent"
              : segmentShade(shadeIndex),
          )}
        />
        <div className="min-w-0">
          <p
            className={cn(
              "text-sm font-medium break-words",
              factor.status !== "contributing" && "text-muted-foreground",
            )}
          >
            {getFactorLabel(factor.factor, copy)}
          </p>
          <p className="text-xs text-muted-foreground">{detail}</p>
          {counterfactual ? (
            <p className="text-xs">
              {counterfactual.decisive ? (
                <span className="font-medium">{copy.decisive} · </span>
              ) : null}
              <span className="text-muted-foreground">
                {copy.withoutFactor(
                  counterfactual.scoreWithout,
                  copy.risks[counterfactual.bandWithout],
                )}
              </span>
            </p>
          ) : null}
        </div>
      </div>
      <span
        className={cn(
          "shrink-0 text-sm font-medium tabular-nums",
          factor.status !== "contributing" && "text-muted-foreground",
        )}
      >
        {factor.status === "not_counted" || factor.status === "unavailable"
          ? "—"
          : formatSignedPoints(factor.contribution)}
      </span>
    </li>
  );
}

function TotalRow({
  label,
  value,
  strong = false,
}: {
  label: string;
  value: string;
  strong?: boolean;
}) {
  return (
    <div className="flex items-start justify-between gap-4">
      <dt
        className={cn(
          "min-w-0 break-words",
          strong ? "font-medium" : "text-muted-foreground",
        )}
      >
        {label}
      </dt>
      <dd
        className={cn(
          "shrink-0 tabular-nums",
          strong ? "font-semibold" : "font-medium",
        )}
      >
        {value}
      </dd>
    </div>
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
    <OrganizationLink
      bin={bin}
      className="block min-w-0 text-sm break-words text-link"
    >
      {name ? `${name} (${bin})` : bin}
    </OrganizationLink>
  ) : (
    "—"
  );
}
