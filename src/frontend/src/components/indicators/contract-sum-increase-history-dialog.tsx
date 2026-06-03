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
import { formatCurrency, formatDate } from "@/lib/formatters";
import { createContractURL } from "@/lib/goszakup";
import { getLocale } from "@/paraglide/runtime.js";
import { useContractSumIncreaseHistory } from "@/shared/api/indicators/contract-sum-increase";

const copyByLocale = {
  ru: {
    ariaLabel: "История договора",
    contract: "Договор",
    description: "История изменений договора",
    loading: "Загрузка...",
    error: "Ошибка загрузки данных",
    contractSum: "Сумма договора",
  },
  en: {
    ariaLabel: "Contract history",
    contract: "Contract",
    description: "Contract change history",
    loading: "Loading...",
    error: "Failed to load data",
    contractSum: "Contract amount",
  },
  kk: {
    ariaLabel: "Шарт тарихы",
    contract: "Шарт",
    description: "Шарт өзгерістерінің тарихы",
    loading: "Жүктелуде...",
    error: "Деректерді жүктеу қатесі",
    contractSum: "Шарт сомасы",
  },
} as const;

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
  const locale = getLocale();
  const copy = copyByLocale[locale];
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
        <Button variant="secondary" size="icon-sm" aria-label={copy.ariaLabel}>
          <FileClock className="h-4 w-4" />
        </Button>
      </DialogTrigger>
      <DialogContent className="grid max-h-[90dvh] grid-rows-[auto_minmax(0,1fr)] gap-0 p-0 sm:max-w-[520px]">
        <DialogHeader className="p-6 pb-0">
          <DialogTitle>
            {copy.contract} #{rootContractId.toString()}
          </DialogTitle>
          <DialogDescription>{copy.description}</DialogDescription>
        </DialogHeader>
        <div className="overflow-y-auto px-6 py-4">
          {isLoading ? (
            <div className="flex min-h-24 items-center justify-center text-sm text-muted-foreground">
              <LoaderCircle className="mr-2 h-4 w-4 animate-spin" />
              {copy.loading}
            </div>
          ) : isError ? (
            <div className="min-h-24 text-sm text-destructive">
              {copy.error}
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
                        {copy.contractSum}
                      </div>
                      <div className="mt-1 flex items-center gap-2">
                        <span className="font-mono font-medium tabular-nums">
                          {formatCurrency(contract.contractSum)}
                        </span>
                        {delta != null && (
                          <span
                            className={
                              delta >= 0
                                ? "text-xs text-green-600"
                                : "text-xs text-red-600"
                            }
                          >
                            {delta >= 0 ? "+" : ""}
                            {delta.toFixed(1)}%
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
