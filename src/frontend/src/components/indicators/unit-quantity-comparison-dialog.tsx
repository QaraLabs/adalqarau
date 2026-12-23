import { useState } from "react";
import { ContractLink } from "@/components/indicators/contract-link";
import { Button } from "@/components/ui/button";
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogHeader,
  DialogTitle,
  DialogTrigger,
} from "@/components/ui/dialog";
import type { UnitQuantityAnomaly } from "@/lib/api/indicators/risk-indicators";
import { useUnitQuantityAnomalyComparison } from "@/lib/api/indicators/risk-indicators";
import { formatCurrency, formatDecimal, formatNumber } from "@/lib/formatters";
import { localizedName } from "@/lib/localized-domain";
import { procurementUnitLabel } from "@/lib/procurement-units";
import * as m from "@/paraglide/messages.js";
import { getLocale } from "@/paraglide/runtime.js";

export function UnitQuantityComparisonDialog({
  anomaly,
}: {
  anomaly: UnitQuantityAnomaly;
}) {
  const [open, setOpen] = useState(false);
  const locale = getLocale();
  const { data, isLoading, error } = useUnitQuantityAnomalyComparison(
    open
      ? { anomalyId: anomaly.id, pagination: { page: 1, limit: 100 } }
      : null,
  );
  const displayAnomaly = data?.anomaly ?? anomaly;

  return (
    <Dialog open={open} onOpenChange={setOpen}>
      <DialogTrigger asChild>
        <Button variant="link" className="h-auto p-0 text-xs">
          {m.risk_indicator_compare_with_group()}
        </Button>
      </DialogTrigger>
      <DialogContent className="max-h-[90vh] max-w-6xl overflow-y-auto">
        <DialogHeader>
          <DialogTitle>{m.risk_indicator_comparison_title()}</DialogTitle>
          <DialogDescription>
            {m.risk_indicator_comparison_description({
              tru: displayAnomaly.refEnstruCode,
              unit: procurementUnitLabel(displayAnomaly.refUnitsCode, locale),
              year: displayAnomaly.year,
            })}
          </DialogDescription>
        </DialogHeader>
        <div className="grid gap-3 rounded-md border p-3 text-sm md:grid-cols-2 lg:grid-cols-4">
          <div>
            {m.risk_indicator_suspicious_price()}:{" "}
            <b>{formatCurrency(displayAnomaly.unitPrice)}</b>
          </div>
          <div>
            {m.risk_indicator_group_average()}:{" "}
            <b>{formatCurrency(displayAnomaly.groupAvgUnitPrice)}</b>
          </div>
          <div>
            {m.risk_indicator_standard_deviation()}:{" "}
            <b>{formatCurrency(displayAnomaly.groupStddevUnitPrice)}</b>
          </div>
          <div>
            {m.risk_indicator_group_size()}:{" "}
            <b>{formatNumber(displayAnomaly.groupSize)}</b>
          </div>
          <div className="font-mono text-xs md:col-span-2 lg:col-span-4">
            z = ({formatNumber(displayAnomaly.unitPrice)} −{" "}
            {formatNumber(displayAnomaly.groupAvgUnitPrice)}) /{" "}
            {formatNumber(displayAnomaly.groupStddevUnitPrice)} ={" "}
            {formatDecimal(displayAnomaly.zscore, 2)}
          </div>
        </div>
        {isLoading ? <p>{m.common_loading()}</p> : null}
        {error ? (
          <p className="text-destructive">
            {m.risk_indicator_comparison_load_error()}
          </p>
        ) : null}
        {data ? (
          <div className="overflow-x-auto rounded-md border">
            <table className="w-full text-sm">
              <thead className="bg-muted/50 text-left">
                <tr>
                  <th className="p-2">{m.risk_indicator_contract()}</th>
                  <th className="p-2">
                    {m.risk_indicator_customer_supplier()}
                  </th>
                  <th className="p-2 text-right">
                    {m.risk_indicator_quantity()}
                  </th>
                  <th className="p-2 text-right">
                    {m.risk_indicator_item_sum()}
                  </th>
                  <th className="p-2 text-right">
                    {m.risk_indicator_unit_price()}
                  </th>
                </tr>
              </thead>
              <tbody>
                {data.positions.map((position) => (
                  <tr
                    key={position.contractPlanId.toString()}
                    className={
                      position.suspicious
                        ? "bg-amber-50 dark:bg-amber-950/20"
                        : "border-t"
                    }
                  >
                    <td className="p-2">
                      <ContractLink id={position.contractId} />
                      {position.suspicious ? (
                        <span className="ml-2 text-xs font-medium">
                          {m.risk_indicator_signal()}
                        </span>
                      ) : null}
                    </td>
                    <td className="p-2 text-xs">
                      <div>
                        {localizedName(position.customer, locale) ||
                          position.customer?.bin}
                      </div>
                      <div className="text-muted-foreground">
                        {localizedName(position.supplier, locale) ||
                          position.supplier?.bin}
                      </div>
                    </td>
                    <td className="p-2 text-right">
                      {formatNumber(position.quantity)}
                    </td>
                    <td className="p-2 text-right">
                      {formatCurrency(position.amount)}
                    </td>
                    <td className="p-2 text-right font-medium">
                      {formatCurrency(position.unitPrice)}
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
            {data.page && data.page.totalCount > data.positions.length ? (
              <p className="border-t p-2 text-xs text-muted-foreground">
                {m.risk_indicator_comparison_truncated({
                  shown: data.positions.length,
                  total: data.page.totalCount,
                })}
              </p>
            ) : null}
          </div>
        ) : null}
      </DialogContent>
    </Dialog>
  );
}
