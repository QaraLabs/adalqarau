import type { CompanyWithIndicators } from "@proto/company_indicators/v1/company_indicators_pb";
import { Link } from "@tanstack/react-router";
import { ChevronRight, Copy, Eye, FileText, Loader2 } from "lucide-react";
import { useMemo } from "react";
import { RiskScore } from "@/components/risk-score";
import { Button } from "@/components/ui/button";
import type { DataTableColumnDef } from "@/components/ui/data-table";
import {
  Tooltip,
  TooltipContent,
  TooltipProvider,
  TooltipTrigger,
} from "@/components/ui/tooltip";
import { useGenerateCompanyReport } from "@/lib/api/company-indicators";
import { localizedFullName, localizedName } from "@/lib/localized-domain";
import { cn } from "@/lib/utils";
import {
  COMPANY_SEARCH_COPY,
  DEFAULT_COMPANY_YEAR,
} from "./-company-search.config";

type CompanySearchColumnsProps = {
  locale: keyof typeof COMPANY_SEARCH_COPY;
  expandedRows: Set<number>;
  toggleRow: (index: number) => void;
  onOpenIndicators: (bin: string) => void;
};

export function useCompanySearchColumns({
  locale,
  expandedRows,
  toggleRow,
  onOpenIndicators,
}: CompanySearchColumnsProps) {
  const copy = COMPANY_SEARCH_COPY[locale];
  const reportMutation = useGenerateCompanyReport();

  return useMemo<DataTableColumnDef<CompanyWithIndicators>[]>(
    () => [
      {
        id: "expand",
        header: "",
        cell: ({ row }) => {
          const isExpanded = expandedRows.has(row.index);
          return (
            <Button
              variant="ghost"
              size="icon"
              className="size-8"
              aria-label={copy.indicatorDetails}
              aria-expanded={isExpanded}
              onClick={(event) => {
                event.stopPropagation();
                toggleRow(row.index);
              }}
            >
              <ChevronRight
                className={cn(
                  "h-4 w-4 transition-transform",
                  isExpanded && "rotate-90",
                )}
              />
            </Button>
          );
        },
        meta: { headerClassName: "w-12", cellClassName: "w-12" },
      },
      {
        accessorKey: "company",
        header: copy.company,
        cell: ({ row }) => {
          const company = row.original.company;
          const bin = company?.bin ?? "";
          const companyName = localizedName(company, locale);
          const companyFullName = localizedFullName(company, locale);
          return (
            <div className="flex min-w-0 flex-col gap-0.5">
              <Link
                to="/organizations/$bin"
                params={{ bin }}
                className="truncate font-medium underline-offset-4 hover:underline focus-visible:rounded-sm focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none"
                onClick={(event) => event.stopPropagation()}
              >
                {companyName || bin}
              </Link>
              {companyFullName && companyFullName !== companyName ? (
                <span className="line-clamp-2 text-sm text-muted-foreground">
                  {companyFullName}
                </span>
              ) : null}
            </div>
          );
        },
      },
      {
        id: "bin",
        header: copy.binLabel,
        cell: ({ row }) => row.original.company?.bin ?? "",
        meta: {
          headerClassName: "w-40 min-w-40 text-center whitespace-nowrap",
          cellClassName:
            "w-40 min-w-40 whitespace-nowrap text-center font-mono text-sm",
        },
      },
      {
        id: "risk",
        header: copy.risk,
        cell: ({ row }) => (
          <RiskScore
            score={row.original.company?.riskScore}
            level={row.original.company?.riskLevel}
            display="compact"
            className="justify-center"
          />
        ),
        meta: {
          headerClassName: "w-40 min-w-40 text-center whitespace-nowrap",
          cellClassName: "w-40 min-w-40 text-center",
        },
      },
      {
        accessorKey: "totalIndicatorCount",
        header: copy.total,
        cell: ({ row }) => (
          <span className="font-medium tabular-nums">
            {row.original.totalIndicatorCount}
          </span>
        ),
        meta: {
          headerClassName: "w-24 min-w-24 text-center whitespace-nowrap",
          cellClassName: "w-24 min-w-24 text-center",
        },
      },
      {
        id: "actions",
        header: copy.actions,
        cell: ({ row }) => {
          const bin = row.original.company?.bin ?? "";
          const isReportCreating =
            reportMutation.isPending && reportMutation.variables?.bin === bin;
          return (
            <div className="flex items-center justify-center gap-1">
              <TooltipProvider>
                <Tooltip>
                  <TooltipTrigger asChild>
                    <Button
                      variant="ghost"
                      size="icon"
                      aria-label={copy.indicatorDetails}
                      onClick={(event) => {
                        event.stopPropagation();
                        onOpenIndicators(bin);
                      }}
                    >
                      <Eye className="h-4 w-4" />
                    </Button>
                  </TooltipTrigger>
                  <TooltipContent>{copy.indicatorDetails}</TooltipContent>
                </Tooltip>
              </TooltipProvider>
              <TooltipProvider>
                <Tooltip>
                  <TooltipTrigger asChild>
                    <Button
                      variant="ghost"
                      size="icon"
                      disabled={!bin || reportMutation.isPending}
                      aria-label={copy.createDocxReport}
                      onClick={(event) => {
                        event.stopPropagation();
                        if (bin) {
                          reportMutation.mutate({
                            bin,
                            year: DEFAULT_COMPANY_YEAR,
                          });
                        }
                      }}
                    >
                      {isReportCreating ? (
                        <Loader2 className="h-4 w-4 animate-spin" />
                      ) : (
                        <FileText className="h-4 w-4" />
                      )}
                    </Button>
                  </TooltipTrigger>
                  <TooltipContent>{copy.createDocxReport}</TooltipContent>
                </Tooltip>
              </TooltipProvider>
              <TooltipProvider>
                <Tooltip>
                  <TooltipTrigger asChild>
                    <Button
                      variant="ghost"
                      size="icon"
                      aria-label={copy.copyBin}
                      onClick={(event) => {
                        event.stopPropagation();
                        void navigator.clipboard.writeText(bin);
                      }}
                    >
                      <Copy className="h-4 w-4" />
                    </Button>
                  </TooltipTrigger>
                  <TooltipContent>{copy.copyBin}</TooltipContent>
                </Tooltip>
              </TooltipProvider>
            </div>
          );
        },
        meta: {
          headerClassName: "w-28 min-w-28 text-center whitespace-nowrap",
          cellClassName: "w-28 min-w-28 text-center",
        },
      },
    ],
    [copy, expandedRows, locale, onOpenIndicators, reportMutation, toggleRow],
  );
}
