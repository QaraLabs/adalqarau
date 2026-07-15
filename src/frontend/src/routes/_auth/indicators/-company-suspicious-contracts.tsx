import { ExternalLink, ShieldAlert } from "lucide-react";
import { RiskScore } from "@/components/risk-score";
import { Badge } from "@/components/ui/badge";
import { Card, CardContent } from "@/components/ui/card";
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table";
import { RiskLevel } from "@/lib/api/company-indicators";
import { formatCurrency, formatDate, timestampToDate } from "@/lib/formatters";
import { createContractURL } from "@/lib/goszakup";
import type { Locale } from "@/lib/locale";
import type { CompanySuspiciousContract } from "./-company-search.model";
import { COMPANY_SEARCH_COPY } from "./-company-search.config";

export function CompanySuspiciousContracts({
  locale,
  total,
  contracts,
}: {
  locale: Locale;
  total: number;
  contracts: CompanySuspiciousContract[];
}) {
  const copy = COMPANY_SEARCH_COPY[locale];
  if (total <= 0) return null;

  return (
    <Card>
      <CardContent className="space-y-4 pt-6">
        <div className="flex items-start justify-between gap-3">
          <div>
            <h3 className="flex items-center gap-2 text-sm font-semibold">
              <ShieldAlert className="text-muted-foreground" />
              {copy.suspiciousContracts}
            </h3>
            <p className="text-xs text-muted-foreground">
              {copy.latestSuspiciousContracts}
            </p>
          </div>
          <Badge variant="secondary" className="text-base font-semibold">
            {total}
          </Badge>
        </div>
        {contracts.length > 0 && (
          <div className="rounded-md border">
            <Table>
              <TableHeader>
                <TableRow>
                  <TableHead className="whitespace-nowrap">
                    {copy.contract}
                  </TableHead>
                  <TableHead className="whitespace-nowrap">
                    {copy.role}
                  </TableHead>
                  <TableHead className="whitespace-nowrap">
                    {copy.score}
                  </TableHead>
                  <TableHead className="whitespace-nowrap">
                    {copy.sum}
                  </TableHead>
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
                        className="inline-flex items-center gap-1 text-sky-600 underline-offset-4 hover:text-sky-500 hover:underline dark:text-sky-400 dark:hover:text-sky-300"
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
                        level={toRiskLevel(entry.contract.score)}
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
      </CardContent>
    </Card>
  );
}

function toRiskLevel(score: number) {
  if (score >= 66) return RiskLevel.HIGH;
  if (score >= 31) return RiskLevel.MEDIUM;
  return RiskLevel.LOW;
}
