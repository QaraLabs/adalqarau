import type { ReactNode } from "react";
import { Files, LoaderCircle } from "lucide-react";
import { Button } from "@/components/ui/button";
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogHeader,
  DialogTitle,
  DialogTrigger,
} from "@/components/ui/dialog";
import { formatCurrency, formatDate } from "@/lib/formatters";
import { localizedTradeMethod } from "@/lib/localized-domain";
import { m } from "@/paraglide/messages.js";
import { getLocale } from "@/paraglide/runtime.js";
import { BinLabel } from "./bin-label";
import { ContractLink } from "./contract-link";

export type RelatedContractRow = {
  id: bigint | number | string;
  crdate?: string | null;
  contractSum?: number | bigint | null;
  faktSum?: number | bigint | null;
  customerBin?: string | null;
  supplierBin?: string | null;
  lastUpdateDate?: string | null;
  faktTradeMethod?: string | null;
  faktTradeMethodKk?: string | null;
};

export function RelatedContractsDialog({
  title,
  triggerLabel,
  description,
  count,
  contracts,
  open,
  onOpenChange,
  page,
  totalPages,
  onPageChange,
  isLoading,
  isError,
}: {
  title: string;
  triggerLabel?: string;
  description?: string;
  count?: number;
  contracts: RelatedContractRow[];
  open: boolean;
  onOpenChange: (open: boolean) => void;
  page: number;
  totalPages: number;
  onPageChange: (page: number) => void;
  isLoading: boolean;
  isError: boolean;
}) {
  const locale = getLocale();
  let contents: ReactNode;
  if (isLoading) {
    contents = (
      <div className="flex min-h-24 items-center justify-center text-sm text-muted-foreground">
        <LoaderCircle className="mr-2 h-4 w-4 animate-spin" />
        {m.common_loading()}
      </div>
    );
  } else if (isError) {
    contents = (
      <p className="min-h-24 text-sm text-destructive">
        {m.related_contracts_error()}
      </p>
    );
  } else if (!contracts.length) {
    contents = (
      <p className="py-8 text-center text-sm text-muted-foreground">
        {m.related_contracts_empty()}
      </p>
    );
  } else {
    contents = (
      <div className="divide-y rounded-md border">
        {contracts.map((contract) => (
          <article
            key={String(contract.id)}
            className="grid gap-3 p-4 sm:grid-cols-[minmax(0,1fr)_auto]"
          >
            <div className="min-w-0">
              <ContractLink
                id={contract.id}
                label={`#${String(contract.id)}`}
                className="font-medium"
              />
              <p className="mt-1 text-xs text-muted-foreground">
                {formatDate(contract.crdate, "D MMMM YYYY")} ·{" "}
                {localizedTradeMethod(contract, locale) ||
                  m.related_contracts_missing_method()}
              </p>
              <dl className="mt-2 grid gap-x-4 gap-y-1 text-xs sm:grid-cols-2">
                <div className="flex items-center gap-1.5">
                  <dt className="text-muted-foreground">
                    {m.related_contracts_customer()}:
                  </dt>
                  <dd>
                    {contract.customerBin ? (
                      <BinLabel bin={contract.customerBin} linkable />
                    ) : (
                      "—"
                    )}
                  </dd>
                </div>
                <div className="flex items-center gap-1.5">
                  <dt className="text-muted-foreground">
                    {m.related_contracts_supplier()}:
                  </dt>
                  <dd>
                    {contract.supplierBin ? (
                      <BinLabel bin={contract.supplierBin} linkable />
                    ) : (
                      "—"
                    )}
                  </dd>
                </div>
                <div className="flex items-center gap-1.5 sm:col-span-2">
                  <dt className="text-muted-foreground">
                    {m.related_contracts_updated()}:
                  </dt>
                  <dd>{formatDate(contract.lastUpdateDate)}</dd>
                </div>
              </dl>
            </div>
            <dl className="space-y-1 text-sm tabular-nums sm:text-right">
              <div>
                <dt className="text-xs text-muted-foreground">
                  {m.related_contracts_actual_sum()}
                </dt>
                <dd className="font-medium">
                  {formatCurrency(contract.faktSum)}
                </dd>
              </div>
              <div>
                <dt className="text-xs text-muted-foreground">
                  {m.related_contracts_contract_sum()}
                </dt>
                <dd>{formatCurrency(contract.contractSum)}</dd>
              </div>
            </dl>
          </article>
        ))}
      </div>
    );
  }

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogTrigger asChild>
        <Button variant="outline" size="sm" className="gap-1.5">
          <Files className="h-3.5 w-3.5" />
          {triggerLabel ??
            (count == null
              ? m.public_indicators_contracts()
              : `${m.public_indicators_contracts()} (${count})`)}
        </Button>
      </DialogTrigger>
      <DialogContent className="grid max-h-[90dvh] grid-rows-[auto_minmax(0,1fr)_auto] gap-0 p-0 sm:max-w-[680px]">
        <DialogHeader className="p-6 pb-0">
          <DialogTitle>{title}</DialogTitle>
          <DialogDescription>
            {description ?? m.related_contracts_description()}
          </DialogDescription>
        </DialogHeader>
        <div className="overflow-y-auto px-6 py-4">{contents}</div>
        {totalPages > 1 ? (
          <div className="flex items-center justify-between border-t px-6 py-4 text-sm">
            <Button
              variant="outline"
              size="sm"
              onClick={() => onPageChange(page - 1)}
              disabled={page <= 1}
            >
              {m.related_contracts_previous()}
            </Button>
            <span className="text-muted-foreground">
              {m.related_contracts_page({ page, totalPages })}
            </span>
            <Button
              variant="outline"
              size="sm"
              onClick={() => onPageChange(page + 1)}
              disabled={page >= totalPages}
            >
              {m.related_contracts_next()}
            </Button>
          </div>
        ) : null}
      </DialogContent>
    </Dialog>
  );
}
