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
import { getLocale } from "@/paraglide/runtime.js";
import { ContractLink } from "./contract-link";

const copyByLocale = {
  ru: {
    loading: "Загрузка...",
    error: "Ошибка загрузки договоров",
    empty: "Договоры не найдены",
    missingMethod: "Способ закупки не указан",
    contracts: "Договоры",
    description: "Договоры со ссылками на реестр государственных закупок",
    previous: "Назад",
    next: "Далее",
    page: (page: number, totalPages: number) => `${page} из ${totalPages}`,
  },
  en: {
    loading: "Loading...",
    error: "Failed to load contracts",
    empty: "No contracts found",
    missingMethod: "Procurement method is not specified",
    contracts: "Contracts",
    description: "Contracts with links to the public procurement register",
    previous: "Previous",
    next: "Next",
    page: (page: number, totalPages: number) => `${page} of ${totalPages}`,
  },
  kk: {
    loading: "Жүктелуде...",
    error: "Шарттарды жүктеу қатесі",
    empty: "Шарттар табылмады",
    missingMethod: "Сатып алу тәсілі көрсетілмеген",
    contracts: "Шарттар",
    description: "Мемлекеттік сатып алу тізіліміне сілтемелері бар шарттар",
    previous: "Артқа",
    next: "Келесі",
    page: (page: number, totalPages: number) => `${page} / ${totalPages}`,
  },
} as const;

export type RelatedContractRow = {
  id: bigint | number | string;
  crdate?: string | null;
  contractSum?: number | bigint | null;
  faktTradeMethod?: string | null;
  faktTradeMethodKk?: string | null;
};

export function RelatedContractsDialog({
  title,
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
  const copy = copyByLocale[locale];
  let contents: ReactNode;
  if (isLoading) {
    contents = (
      <div className="flex min-h-24 items-center justify-center text-sm text-muted-foreground">
        <LoaderCircle className="mr-2 h-4 w-4 animate-spin" />
        {copy.loading}
      </div>
    );
  } else if (isError) {
    contents = (
      <p className="min-h-24 text-sm text-destructive">{copy.error}</p>
    );
  } else if (!contracts.length) {
    contents = (
      <p className="py-8 text-center text-sm text-muted-foreground">
        {copy.empty}
      </p>
    );
  } else {
    contents = (
      <div className="divide-y rounded-md border">
        {contracts.map((contract) => (
          <div
            key={String(contract.id)}
            className="grid gap-2 p-4 sm:grid-cols-[1fr_auto]"
          >
            <div>
              <ContractLink
                id={contract.id}
                label={`#${String(contract.id)}`}
                className="font-medium"
              />
              <p className="mt-1 text-xs text-muted-foreground">
                {formatDate(contract.crdate, "D MMMM YYYY")} ·{" "}
                {localizedTradeMethod(contract, locale) || copy.missingMethod}
              </p>
            </div>
            <p className="text-sm font-medium tabular-nums">
              {formatCurrency(contract.contractSum)}
            </p>
          </div>
        ))}
      </div>
    );
  }

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogTrigger asChild>
        <Button variant="outline" size="sm" className="gap-1.5">
          <Files className="h-3.5 w-3.5" />
          {count == null ? copy.contracts : `${copy.contracts} (${count})`}
        </Button>
      </DialogTrigger>
      <DialogContent className="grid max-h-[90dvh] grid-rows-[auto_minmax(0,1fr)_auto] gap-0 p-0 sm:max-w-[680px]">
        <DialogHeader className="p-6 pb-0">
          <DialogTitle>{title}</DialogTitle>
          <DialogDescription>{copy.description}</DialogDescription>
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
              {copy.previous}
            </Button>
            <span className="text-muted-foreground">
              {copy.page(page, totalPages)}
            </span>
            <Button
              variant="outline"
              size="sm"
              onClick={() => onPageChange(page + 1)}
              disabled={page >= totalPages}
            >
              {copy.next}
            </Button>
          </div>
        ) : null}
      </DialogContent>
    </Dialog>
  );
}
