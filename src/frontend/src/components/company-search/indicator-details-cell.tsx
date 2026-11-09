import type { ReactNode } from "react";
import { useIndicatorCopy } from "@/components/indicators/indicator-copy";
import { TruCodeLabel } from "@/components/indicators/tru-code-label";
import type { IndicatorDetails } from "@/lib/api/company-indicators";
import {
  formatCurrency,
  formatMonthName,
  formatNumber,
  formatPercent,
} from "@/lib/formatters";
import type { Locale } from "@/lib/locale";
import { localizedTradeMethod } from "@/lib/localized-domain";
import { formatShareMetric, signalMetricLabel } from "@/lib/signal-metrics";
import { m } from "@/paraglide/messages.js";

type IndicatorDetailsCopy = Record<string, string>;

function DetailPanel({ children }: { children: ReactNode }) {
  return (
    <div className="flex flex-col gap-1.5 rounded-md bg-muted/40 p-2.5 text-sm">
      {children}
    </div>
  );
}

function DetailRow({
  label,
  children,
  emphasis,
}: {
  label: ReactNode;
  children: ReactNode;
  emphasis?: boolean;
}) {
  return (
    <div className="flex items-center justify-between gap-3">
      <span className="text-muted-foreground">{label}</span>
      <span className={emphasis ? "font-semibold" : "font-medium"}>
        {children}
      </span>
    </div>
  );
}

function IndicatorDetailsCell({
  details,
  copy,
  locale,
}: {
  details?: IndicatorDetails;
  copy: IndicatorDetailsCopy;
  locale: Locale;
}) {
  const indicatorCopy = useIndicatorCopy();

  if (!details) return <span className="text-muted-foreground">-</span>;

  if (details.dumpingContract) {
    const d = details.dumpingContract;
    return (
      <DetailPanel>
        <DetailRow label={`${indicatorCopy.dumping}:`} emphasis>
          {formatPercent(d.dumpingPercentage)}
        </DetailRow>
        <DetailRow label={`${indicatorCopy.plannedSum}:`}>
          {formatCurrency(d.totalPlannedSum)}
        </DetailRow>
        <DetailRow label={`${indicatorCopy.contract}:`}>
          {formatCurrency(d.totalContractSum)}
        </DetailRow>
      </DetailPanel>
    );
  }

  if (details.contractDiff) {
    const d = details.contractDiff;
    return (
      <DetailPanel>
        <DetailRow label={copy.amountIncrease} emphasis>
          {formatPercent(d.contractSumDiffPercent)}
        </DetailRow>
        <DetailRow label={copy.contractCount}>{d.contractCount}</DetailRow>
      </DetailPanel>
    );
  }

  if (details.customerSupplierPair) {
    const d = details.customerSupplierPair;
    return (
      <DetailPanel>
        <DetailRow label={`${indicatorCopy.contracts}:`} emphasis>
          {d.count}
        </DetailRow>
        <DetailRow label={`${indicatorCopy.customerPercent}:`}>
          {formatPercent(d.customerPercentage)}
        </DetailRow>
        <DetailRow label={`${indicatorCopy.supplierPercent}:`}>
          {formatPercent(d.supplierPercentage)}
        </DetailRow>
      </DetailPanel>
    );
  }

  if (details.problematicContract) {
    const d = details.problematicContract;
    const days =
      d.crdate && d.payDate
        ? Math.abs(
            Math.round(
              (new Date(d.payDate).getTime() - new Date(d.crdate).getTime()) /
                (1000 * 60 * 60 * 24),
            ),
          )
        : null;
    return (
      <DetailPanel>
        {d.contractNumberSys && (
          <DetailRow label={copy.contractNumber}>
            <span className="text-xs">{d.contractNumberSys}</span>
          </DetailRow>
        )}
        {days != null && (
          <DetailRow label={copy.acceleration} emphasis>
            {m.company_search_days({ count: days }, { locale })}
          </DetailRow>
        )}
        <DetailRow label={`${indicatorCopy.paymentAmount}:`}>
          {formatCurrency(d.paySum)}
        </DetailRow>
      </DetailPanel>
    );
  }

  if (details.frequentCobidders) {
    const d = details.frequentCobidders;
    return (
      <DetailPanel>
        <DetailRow label={`${indicatorCopy.jointTenders}:`} emphasis>
          {d.jointTenderCount}
        </DetailRow>
        <DetailRow label={`${copy.company}:`}>
          {formatPercent(d.participantPercentage)}
        </DetailRow>
        <DetailRow label={`${copy.partner}:`}>
          {formatPercent(d.counterpartyPercentage)}
        </DetailRow>
      </DetailPanel>
    );
  }

  if (details.anomalousPrices) {
    const d = details.anomalousPrices;
    return (
      <DetailPanel>
        <DetailRow label={copy.price} emphasis>
          {formatCurrency(d.actualPrice)}
        </DetailRow>
        {d.enstruDeviationPercentage != null && (
          <DetailRow label={copy.enstruDeviation}>
            {formatPercent(d.enstruDeviationPercentage)}
          </DetailRow>
        )}
        {d.goszakupDeviationPercentage != null && (
          <DetailRow label={copy.goszakupDeviation}>
            {formatPercent(d.goszakupDeviationPercentage)}
          </DetailRow>
        )}
        {d.refEnstruCode && (
          <DetailRow label={`${indicatorCopy.truCode}:`}>
            <TruCodeLabel code={d.refEnstruCode} />
          </DetailRow>
        )}
      </DetailPanel>
    );
  }

  if (details.contractFragmentation) {
    const d = details.contractFragmentation;
    return (
      <DetailPanel>
        <DetailRow label={copy.period} emphasis>
          {formatMonthName(d.monthStart)} – {formatMonthName(d.monthEnd)}
        </DetailRow>
        {d.faktTradeMethod && (
          <DetailRow label={`${indicatorCopy.procurementMethod}:`}>
            <span className="text-xs">
              {localizedTradeMethod(d, locale) || d.faktTradeMethod}
            </span>
          </DetailRow>
        )}
        {d.refEnstruCode && (
          <DetailRow label={`${indicatorCopy.truCode}:`}>
            <TruCodeLabel code={d.refEnstruCode} />
          </DetailRow>
        )}
      </DetailPanel>
    );
  }

  if (details.signalMetrics) {
    const d = details.signalMetrics;
    const values = [
      ...Object.entries(d.amounts).map(
        ([key, value]) => [key, formatCurrency(value)] as const,
      ),
      ...Object.entries(d.shares).map(
        ([key, value]) => [key, formatShareMetric(value)] as const,
      ),
      ...Object.entries(d.counts).map(
        ([key, value]) => [key, formatNumber(Number(value))] as const,
      ),
    ];
    if (!values.length && !d.refEnstruCode) {
      return <span className="text-muted-foreground">-</span>;
    }
    return (
      <DetailPanel>
        {values.map(([key, value], index) => (
          <DetailRow
            key={key}
            label={`${signalMetricLabel(key)}:`}
            emphasis={index === 0}
          >
            {value}
          </DetailRow>
        ))}
        {d.refEnstruCode && (
          <DetailRow label={`${indicatorCopy.truCode}:`}>
            <TruCodeLabel code={d.refEnstruCode} />
          </DetailRow>
        )}
      </DetailPanel>
    );
  }

  return <span className="text-muted-foreground">-</span>;
}

export { IndicatorDetailsCell };
export type { IndicatorDetailsCopy };
