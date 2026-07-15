import { Link } from "@tanstack/react-router";
import { ExternalLink, Users } from "lucide-react";
import { DetailList } from "@/components/detail-list";
import {
  StatusActions,
  StatusBadge,
} from "@/components/indicators/status-actions";
import { RiskBadge, RiskProgress } from "@/components/risk-badge";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@/components/ui/card";
import { Progress } from "@/components/ui/progress";
import {
  Sheet,
  SheetContent,
  SheetHeader,
  SheetTitle,
} from "@/components/ui/sheet";
import type { SuspiciousContract } from "@/lib/api/suspicious-contracts";
import { IndicatorVerdict } from "@/lib/api/suspicious-contracts";
import {
  formatCurrency,
  formatRelativeTime,
  formatTimestamp,
  timestampToDate,
} from "@/lib/formatters";
import { createContractURL } from "@/lib/goszakup";
import type { Locale } from "@/lib/locale";
import type { SuspiciousContractsCopy } from "./-suspicious-contracts.copy";
import {
  customerName,
  formatContribution,
  formatPrecision,
  getActiveFactors,
  getFactorLabel,
  getRiskInfo,
  groupScoreHistory,
  participantSupplierName,
  riskToneFromScore,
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
  }>;
  isViewer: boolean;
  mutationPending: boolean;
};

type SuspiciousContractsDetailActions = {
  close: () => void;
  changeStatus: (contract: SuspiciousContract, status: number) => void;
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
    contract: selectedContract,
    historyItems,
    isViewer,
    mutationPending,
  } = view;

  return (
    /* Detail drawer */
    <Sheet
      open={!!selectedId}
      onOpenChange={(open) => !open && actions.close()}
    >
      <SheetContent className="w-full overflow-y-auto sm:max-w-lg">
        <SheetHeader>
          <SheetTitle>{copy.contractDetails}</SheetTitle>
        </SheetHeader>
        {selectedContract && (
          <div className="mt-4 space-y-5">
            <ScoreExplanation contract={selectedContract} copy={copy} />

            {/* Basic info */}
            <div className="grid grid-cols-2 gap-3">
              <DetailList.InfoItem
                label={copy.contractNumber}
                value={
                  <a
                    href={createContractURL(selectedContract.contractId)}
                    target="_blank"
                    rel="noopener noreferrer"
                    className="flex items-center gap-1 font-mono text-xs text-sky-600 underline-offset-4 hover:text-sky-500 hover:underline dark:text-sky-400 dark:hover:text-sky-300"
                  >
                    {selectedContract.contractNumber ||
                      String(selectedContract.contractId)}
                    <ExternalLink data-icon="inline-end" />
                  </a>
                }
              />
              <DetailList.InfoItem
                label={copy.riskScore}
                value={
                  <RiskBadge tone={riskToneFromScore(selectedContract.score)}>
                    {selectedContract.score} -{" "}
                    {getRiskInfo(selectedContract.riskLevel, copy).label}
                  </RiskBadge>
                }
              />
              <DetailList.InfoItem
                label={copy.customer}
                value={
                  selectedContract.customerBin ? (
                    <Link
                      to="/indicators/company-search"
                      search={{ bin: selectedContract.customerBin }}
                      className="text-sm text-sky-600 underline-offset-4 hover:text-sky-500 hover:underline dark:text-sky-400 dark:hover:text-sky-300"
                    >
                      {customerName(selectedContract, locale)
                        ? `${customerName(selectedContract, locale)} (${selectedContract.customerBin})`
                        : selectedContract.customerBin}
                    </Link>
                  ) : (
                    "—"
                  )
                }
              />
              <DetailList.InfoItem
                label={copy.supplier}
                value={
                  selectedContract.supplierBin ? (
                    <Link
                      to="/indicators/company-search"
                      search={{ bin: selectedContract.supplierBin }}
                      className="text-sm text-sky-600 underline-offset-4 hover:text-sky-500 hover:underline dark:text-sky-400 dark:hover:text-sky-300"
                    >
                      {supplierName(selectedContract, locale)
                        ? `${supplierName(selectedContract, locale)} (${selectedContract.supplierBin})`
                        : selectedContract.supplierBin}
                    </Link>
                  ) : (
                    "—"
                  )
                }
              />
              <DetailList.InfoItem
                label={copy.contractSum}
                value={
                  selectedContract.contractSum
                    ? formatCurrency(selectedContract.contractSum)
                    : "—"
                }
              />
              <DetailList.InfoItem
                label={copy.updated}
                value={formatRelativeTime(
                  timestampToDate(selectedContract.lastUpdateDate),
                )}
              />
            </div>

            {selectedContract.participants.length > 0 && (
              <Card size="sm">
                <CardHeader>
                  <CardTitle className="flex items-center gap-2 text-sm">
                    <Users data-icon="inline-start" />
                    {copy.procurementParticipants}
                  </CardTitle>
                </CardHeader>
                <CardContent>
                  <DetailList>
                    {selectedContract.participants.map((participant) => (
                      <DetailList.Item
                        key={`${participant.supplierBin}-${String(
                          participant.supplierPid,
                        )}`}
                        title={
                          participantSupplierName(participant, locale) ||
                          participant.supplierBin
                        }
                        description={participant.supplierBin}
                        action={
                          <Button variant="link" size="sm" asChild>
                            <Link
                              to="/indicators/company-search"
                              search={{ bin: participant.supplierBin }}
                            >
                              {copy.check}
                            </Link>
                          </Button>
                        }
                      />
                    ))}
                  </DetailList>
                </CardContent>
              </Card>
            )}

            {!isViewer && (
              <Card size="sm">
                <CardContent>
                  <div className="flex flex-wrap items-start justify-between gap-3">
                    <div className="space-y-2">
                      <div className="flex flex-wrap items-center gap-2">
                        <span className="text-sm text-muted-foreground">
                          {copy.status}
                        </span>
                        <StatusBadge
                          status={selectedContract.contractVerdict}
                          reason={selectedContract.verdictComment}
                          assignedToName={selectedContract.verdictUpdatedByName}
                        />
                      </div>
                      {selectedContract.verdictUpdatedAt ? (
                        <p className="text-xs text-muted-foreground">
                          {copy.lastChange(
                            selectedContract.verdictUpdatedByName ||
                              copy.analyst,
                            formatTimestamp(selectedContract.verdictUpdatedAt),
                          )}
                        </p>
                      ) : (
                        <p className="text-xs text-muted-foreground">
                          {copy.statusNeverChanged}
                        </p>
                      )}
                      {selectedContract.verdictComment ? (
                        <p className="text-sm text-muted-foreground">
                          {selectedContract.verdictComment}
                        </p>
                      ) : null}
                    </div>
                    <StatusActions
                      currentStatus={selectedContract.contractVerdict}
                      onStatusChange={(status) =>
                        actions.changeStatus(selectedContract, status)
                      }
                      disabled={mutationPending}
                    />
                  </div>
                </CardContent>
              </Card>
            )}
            {/* Factor breakdowns */}
            {selectedContract.factorBreakdowns.length > 0 && (
              <div>
                <h4 className="mb-2 text-sm font-medium">
                  {copy.riskFactorBreakdown}
                </h4>
                <DetailList>
                  {[...selectedContract.factorBreakdowns]
                    .sort((a, b) => b.contribution - a.contribution)
                    .map((f, i) => {
                      const currentFeedback =
                        selectedContract.indicatorFeedback.find(
                          (item) => item.indicatorId === f.factor,
                        );

                      return (
                        <DetailList.Item
                          key={i}
                          title={getFactorLabel(f.factor, copy)}
                          description={
                            <span className="flex flex-col gap-2">
                              <span className="flex flex-wrap gap-1">
                                <Badge variant="secondary">
                                  {copy.precision(formatPrecision(f.precision))}
                                </Badge>
                                {currentFeedback ? (
                                  <Badge variant="secondary">
                                    {
                                      copy.indicatorVerdicts[
                                        currentFeedback.verdict
                                      ]
                                    }
                                  </Badge>
                                ) : null}
                              </span>
                              <Progress
                                value={Math.min(
                                  100,
                                  Math.max(4, f.contribution),
                                )}
                              />
                              <span>
                                {copy.value(f.value)} ·{" "}
                                {copy.weight(`${(f.weight * 100).toFixed(0)}%`)}
                              </span>
                            </span>
                          }
                          action={copy.contribution(
                            formatContribution(f.contribution),
                          )}
                        />
                      );
                    })}
                </DetailList>
              </div>
            )}

            {/* All top reasons */}
            {selectedContract.topReasons.length > 0 && (
              <div>
                <h4 className="mb-2 text-sm font-medium">{copy.mainRisks}</h4>
                <DetailList>
                  {selectedContract.topReasons.map((r, i) => (
                    <DetailList.Item key={i} title={r} />
                  ))}
                </DetailList>
              </div>
            )}

            {!isViewer && selectedContract.verdictHistory.length > 0 && (
              <div>
                <h4 className="mb-2 text-sm font-medium">
                  {copy.statusHistory}
                </h4>
                <DetailList>
                  {selectedContract.verdictHistory.map((entry, index) => (
                    <DetailList.Item
                      key={`${String(entry.createdBy)}-${index}`}
                      title={
                        <span className="flex items-center gap-2">
                          <StatusBadge status={entry.verdict} />
                          <span className="text-xs text-muted-foreground">
                            {entry.createdByName || copy.analyst}
                          </span>
                        </span>
                      }
                      description={entry.comment}
                      action={formatTimestamp(entry.createdAt)}
                    />
                  ))}
                </DetailList>
              </div>
            )}

            {/* Score history */}
            {historyItems && historyItems.length > 0 && (
              <div>
                <h4 className="mb-2 text-sm font-medium">
                  {copy.scoreHistory}
                </h4>
                <DetailList>
                  {groupScoreHistory(historyItems).map((group, i) => {
                    const riskInfo = getRiskInfo(group.riskLevel, copy);
                    return (
                      <DetailList.Item
                        key={i}
                        title={group.score}
                        description={
                          <RiskBadge tone={riskInfo.tone}>
                            {riskInfo.label}
                          </RiskBadge>
                        }
                        action={
                          group.from === group.to
                            ? group.from
                            : `${group.to} — ${group.from}`
                        }
                      />
                    );
                  })}
                </DetailList>
              </div>
            )}
          </div>
        )}
      </SheetContent>
    </Sheet>
  );
}

function ScoreExplanation({
  contract,
  copy,
}: {
  contract: SuspiciousContract;
  copy: SuspiciousContractsCopy;
}) {
  const riskInfo = getRiskInfo(contract.riskLevel, copy);
  const activeFactors = getActiveFactors(contract);
  const topFactors = activeFactors.slice(0, 3);
  const confirmedFactors = contract.indicatorFeedback.filter(
    (item) => item.verdict === IndicatorVerdict.CONFIRMED,
  ).length;

  return (
    <Card size="sm">
      <CardContent>
        <div className="flex flex-wrap items-start justify-between gap-3">
          <div>
            <p className="text-sm font-medium">{copy.riskEvaluation}</p>
            <p className="text-xs text-muted-foreground">
              {topFactors.length
                ? copy.scoreByActiveFactors
                : copy.scoreNoActiveFactors}
            </p>
          </div>
          <RiskBadge tone={riskInfo.tone}>
            {contract.score} · {riskInfo.label}
          </RiskBadge>
        </div>

        <RiskProgress value={contract.score} />

        <div className="mt-3 grid gap-2 sm:grid-cols-3">
          <Card size="sm">
            <CardContent>
              <CardTitle className="text-center">
                {activeFactors.length}
              </CardTitle>
              <CardDescription className="mt-1 text-center text-xs">
                {copy.activeFactors}
              </CardDescription>
            </CardContent>
          </Card>
          <Card size="sm">
            <CardContent>
              <CardTitle className="text-center">{confirmedFactors}</CardTitle>
              <CardDescription className="mt-1 text-center text-xs">
                {copy.confirmed}
              </CardDescription>
            </CardContent>
          </Card>
          <Card size="sm">
            <CardContent>
              <CardTitle className="text-center">
                {contract.participants.length}
              </CardTitle>
              <CardDescription className="mt-1 text-center text-xs">
                {copy.participants}
              </CardDescription>
            </CardContent>
          </Card>
        </div>

        {topFactors.length > 0 && (
          <div className="mt-3 space-y-2">
            {topFactors.map((factor) => (
              <div key={factor.factor} className="space-y-1.5">
                <div className="flex items-center justify-between gap-3 text-xs">
                  <span className="font-medium">
                    {getFactorLabel(factor.factor, copy)}
                  </span>
                  <span className="text-muted-foreground">
                    {formatContribution(factor.contribution)} ·{" "}
                    {copy.precisionInline(formatPrecision(factor.precision))}
                  </span>
                </div>
                <Progress
                  value={Math.min(100, Math.max(4, factor.contribution))}
                />
              </div>
            ))}
          </div>
        )}
      </CardContent>
    </Card>
  );
}
