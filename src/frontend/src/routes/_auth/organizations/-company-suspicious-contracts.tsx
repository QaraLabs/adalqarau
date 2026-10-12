import { ExternalLink } from "lucide-react";
import { RiskScore } from "@/components/risk-score";
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table";
import {
  formatCurrency,
  formatDate,
  formatNumber,
  timestampToDate,
} from "@/lib/formatters";
import { createContractURL } from "@/lib/goszakup";
import type { Locale } from "@/lib/locale";
import { m } from "@/paraglide/messages.js";
import type { CompanySuspiciousContract } from "./-company-search.model";
import { COMPANY_SEARCH_COPY } from "./-company-search.config";

/**
 * The organization's latest contracts in the review queue. `actions` holds
 * the links to the full queue, where the rest of `total` can be reviewed.
 */
export function CompanySuspiciousContracts({
  locale,
  total,
  contracts,
  actions,
}: {
  locale: Locale;
  total: number;
  contracts: CompanySuspiciousContract[];
  actions?: React.ReactNode;
}) {
  const copy = COMPANY_SEARCH_COPY[locale];
  if (total <= 0) return null;

  return (
    <div className="space-y-3">
      <div className="flex flex-wrap items-end justify-between gap-3">
        <div className="min-w-0">
          <h3 className="flex items-baseline gap-2 text-sm font-semibold">
            {copy.suspiciousContracts}
            <span className="font-normal text-muted-foreground tabular-nums">
              {formatNumber(total)}
            </span>
          </h3>
          <p className="text-xs text-muted-foreground">
            {copy.latestSuspiciousContracts} ·{" "}
            {m.company_search_contract_role_matches()}
          </p>
        </div>
        {actions ? <div className="flex flex-wrap gap-2">{actions}</div> : null}
      </div>
      {contracts.length > 0 && (
        <div className="rounded-md border">
          <Table>
            <TableHeader>
              <TableRow>
                <TableHead className="whitespace-nowrap">
                  {copy.contract}
                </TableHead>
                <TableHead className="whitespace-nowrap">{copy.role}</TableHead>
                <TableHead className="whitespace-nowrap">
                  {copy.score}
                </TableHead>
                <TableHead className="whitespace-nowrap">{copy.sum}</TableHead>
                <TableHead className="whitespace-nowrap">
                  {copy.updated}
                </TableHead>
              </TableRow>
            </TableHeader>
            <TableBody>
              {contracts.map((entry) => (
                <TableRow key={entry.contract.contractId}>
                  <TableCell>
                    <a
                      href={createContractURL(entry.contract.contractId)}
                      target="_blank"
                      rel="noopener noreferrer"
                      className="inline-flex items-center gap-1 text-link"
                    >
                      {entry.contract.contractNumber ||
                        entry.contract.contractId}
                      <ExternalLink className="h-3 w-3" />
                    </a>
                  </TableCell>
                  <TableCell>
                    {entry.isCustomer && entry.isSupplier
                      ? copy.customerAndSupplier
                      : entry.isCustomer
                        ? copy.roleCustomer
                        : entry.isSupplier
                          ? copy.roleSupplier
                          : "-"}
                  </TableCell>
                  <TableCell>
                    <RiskScore
                      score={entry.contract.score}
                      level={entry.contract.riskLevel}
                      display="compact"
                    />
                  </TableCell>
                  <TableCell>
                    {formatCurrency(entry.contract.contractSum)}
                  </TableCell>
                  <TableCell>
                    {entry.contract.lastUpdateDate
                      ? formatDate(
                          timestampToDate(entry.contract.lastUpdateDate),
                          "DD.MM.YYYY",
                        )
                      : "—"}
                  </TableCell>
                </TableRow>
              ))}
            </TableBody>
          </Table>
        </div>
      )}
    </div>
  );
}
