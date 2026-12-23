import type {
  AnomalousPrice,
  GetAnomalousPriceComparisonResponse,
} from "@proto/indicators/v1/anomalous_prices_pb";
import type { ReactNode } from "react";
import {
  Tooltip,
  TooltipContent,
  TooltipTrigger,
} from "@/components/ui/tooltip";
import { formatNumber, formatPercent, formatPrice } from "@/lib/formatters";
import { m } from "@/paraglide/messages.js";

/** A column header that explains its numbers. */
export function ExplainedHeader({
  children,
  explanation,
}: {
  children: ReactNode;
  explanation: string;
}) {
  return (
    <Tooltip>
      <TooltipTrigger className="cursor-help underline decoration-dotted underline-offset-4">
        {children}
      </TooltipTrigger>
      <TooltipContent className="max-w-xs whitespace-normal">
        {explanation}
      </TooltipContent>
    </Tooltip>
  );
}

/** The price of the item, and the price per piece when that is compared. */
export function ItemPrice({ item }: { item: AnomalousPrice }) {
  const perPiece =
    item.comparedPrice != null && item.comparedPrice !== item.actualPrice;
  return (
    <div className="tabular-nums">
      <div>{formatPrice(item.actualPrice)}</div>
      {perPiece ? (
        <div className="text-xs font-normal text-muted-foreground">
          {m.anomalous_price_per_piece({
            price: formatPrice(item.comparedPrice),
          })}
        </div>
      ) : null}
    </div>
  );
}

/** The quartiles, the median, and the size of the item's group. */
export function UsualRange({ item }: { item: AnomalousPrice }) {
  if (
    item.goszakupLowerQuartile == null ||
    item.goszakupUpperQuartile == null
  ) {
    return "—";
  }
  return (
    <div className="tabular-nums">
      <div>
        {formatPrice(item.goszakupLowerQuartile)} –{" "}
        {formatPrice(item.goszakupUpperQuartile)}
      </div>
      <div className="text-xs text-muted-foreground">
        {m.anomalous_group_summary({
          median: formatPrice(item.goszakupMedianPrice),
          count: formatNumber(Number(item.goszakupGroupSize ?? 0n)),
        })}
      </div>
    </div>
  );
}

function Fact({ label, children }: { label: string; children: ReactNode }) {
  return (
    <div>
      <dt className="text-muted-foreground">{label}</dt>
      <dd className="font-medium tabular-nums">{children}</dd>
    </div>
  );
}

/**
 * Every number the decision follows from: the compared price is at or above
 * the boundary, and the boundary follows from the quartiles and the median.
 */
export function PriceDecision({
  comparison,
  referencePrice,
}: {
  comparison: GetAnomalousPriceComparisonResponse;
  referencePrice?: number;
}) {
  const comparedPrice =
    comparison.actual?.comparedPrice ?? comparison.actual?.price;
  const hasQuartiles =
    comparison.lowerQuartile != null && comparison.upperQuartile != null;
  return (
    <div className="space-y-3 rounded-md border bg-muted/30 p-4 text-sm">
      <dl className="grid gap-3 sm:grid-cols-3">
        <Fact label={m.anomalous_comparison_compared_price()}>
          {formatPrice(comparedPrice)}
        </Fact>
        <Fact label={m.anomalous_boundary()}>
          {formatPrice(comparison.boundaryPrice)}
        </Fact>
        <Fact label={m.anomalous_usual_range()}>
          {hasQuartiles
            ? `${formatPrice(comparison.lowerQuartile)} – ${formatPrice(comparison.upperQuartile)}`
            : "—"}
        </Fact>
        <Fact label={m.anomalous_comparison_reference_median()}>
          {formatPrice(comparison.medianPrice)}
        </Fact>
        <Fact label={m.anomalous_above_median()}>
          {formatPercent(comparison.deviationPercentage)}
        </Fact>
        <Fact label={m.anomalous_group_size()}>
          {comparison.groupSize != null
            ? formatNumber(Number(comparison.groupSize))
            : "—"}
        </Fact>
        {referencePrice != null && referencePrice > 0 ? (
          <Fact label={m.anomalous_reference_price()}>
            {formatPrice(referencePrice)}
          </Fact>
        ) : null}
      </dl>
      {comparison.boundaryPrice != null ? (
        <p className="text-muted-foreground">
          {m.anomalous_comparison_boundary_rule()}
        </p>
      ) : null}
      {referencePrice != null && referencePrice > 0 ? (
        <p className="text-muted-foreground">
          {m.anomalous_comparison_reference_note()}
        </p>
      ) : null}
    </div>
  );
}
