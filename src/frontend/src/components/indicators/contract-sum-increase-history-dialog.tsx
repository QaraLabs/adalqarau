import { FileClock, LoaderCircle } from "lucide-react";
import { useState } from "react";
import { Button } from "@/components/ui/button";
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogHeader,
  DialogTitle,
  DialogTrigger,
} from "@/components/ui/dialog";
import { useContractSumIncreaseHistory } from "@/lib/api/indicators/contract-sum-increase";
import {
  formatCurrency,
  formatDate,
  formatSignedPercent,
} from "@/lib/formatters";
import { createContractURL } from "@/lib/goszakup";
import { m } from "@/paraglide/messages.js";

function getDelta(current: number, previous?: number) {
  if (previous == null || previous === 0) return null;
  return ((current - previous) / previous) * 100;
}

export function ContractSumIncreaseHistoryDialog({
  rootContractId,
}: {
  rootContractId: bigint;
}) {
  const [open, setOpen] = useState(false);
  const { data, isLoading, isError } = useContractSumIncreaseHistory(
    rootContractId,
    open,
  );

  const contracts = [...(data?.contracts[0]?.contracts ?? [])].sort((a, b) =>
    b.crdate.localeCompare(a.crdate),
  );

  return (
    <Dialog open={open} onOpenChange={setOpen}>
      <DialogTrigger asChild>
        <Button
          variant="secondary"
          size="icon-sm"
          aria-label={m.contract_history_aria_label()}
        >
          <FileClock className="h-4 w-4" />
        </Button>
      </DialogTrigger>
      <DialogContent className="grid max-h-[90dvh] grid-rows-[auto_minmax(0,1fr)] gap-0 p-0 sm:max-w-[520px]">
        <DialogHeader className="p-6 pb-0">
          <DialogTitle>
            {m.indicator_copy_contract()} #{rootContractId.toString()}
          </DialogTitle>
          <DialogDescription>
            {m.contract_history_description()}
          </DialogDescription>
        </DialogHeader>
        <div className="overflow-y-auto px-6 py-4">
          {isLoading ? (
            <div className="flex min-h-24 items-center justify-center text-sm text-muted-foreground">
              <LoaderCircle className="mr-2 h-4 w-4 animate-spin" />
              {m.common_loading()}
            </div>
          ) : isError ? (
            <div className="min-h-24 text-sm text-destructive">
              {m.contract_history_error()}
            </div>
          ) : (
            <div className="space-y-6">
              {contracts.map((contract, index) => {
                const previous = contracts[index + 1];
                const delta = getDelta(
                  contract.contractSum,
                  previous?.contractSum,
                );

                return (
                  <div key={String(contract.id)} className="space-y-2">
                    <div className="flex items-start justify-between gap-3">
                      <a
                        href={createContractURL(contract.id)}
                        target="_blank"
                        rel="noopener noreferrer"
                        className="font-medium hover:underline"
                      >
                        #{contract.id.toString()}
                      </a>
                      <span className="text-sm text-muted-foreground">
                        {formatDate(contract.crdate, "D MMMM YYYY")}
                      </span>
                    </div>
                    <div className="rounded-lg border p-4 text-sm">
                      <div className="text-muted-foreground">
                        {m.suspicious_contracts_contract_sum()}
                      </div>
                      <div className="mt-1 flex items-center gap-2">
                        <span className="font-mono font-medium tabular-nums">
                          {formatCurrency(contract.contractSum)}
                        </span>
                        {delta != null && (
                          <span
                            className={
                              delta >= 0
                                ? "text-xs text-green-700 dark:text-green-400"
                                : "text-xs text-red-700 dark:text-red-400"
                            }
                          >
                            {formatSignedPercent(delta)}
                          </span>
                        )}
                      </div>
                    </div>
                  </div>
                );
              })}
            </div>
          )}
        </div>
      </DialogContent>
    </Dialog>
  );
}
