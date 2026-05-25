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
import type { Contract } from "@/gen/shared/v1/shared_pb";
import { formatCurrency, formatDate } from "@/lib/formatters";
import { ContractLink } from "./contract-link";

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
  contracts: Contract[];
  open: boolean;
  onOpenChange: (open: boolean) => void;
  page: number;
  totalPages: number;
  onPageChange: (page: number) => void;
  isLoading: boolean;
  isError: boolean;
}) {
  let contents: ReactNode;
  if (isLoading) {
    contents = (
      <div className="flex min-h-24 items-center justify-center text-sm text-muted-foreground">
        <LoaderCircle className="mr-2 h-4 w-4 animate-spin" />
        Загрузка...
      </div>
    );
  } else if (isError) {
    contents = (
      <p className="min-h-24 text-sm text-destructive">
        Ошибка загрузки договоров
      </p>
    );
  } else if (!contracts.length) {
    contents = (
      <p className="py-8 text-center text-sm text-muted-foreground">
        Договоры не найдены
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
                {contract.faktTradeMethod || "Способ закупки не указан"}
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
          {count == null ? "Договоры" : `Договоры (${count})`}
        </Button>
      </DialogTrigger>
      <DialogContent className="grid max-h-[90dvh] grid-rows-[auto_minmax(0,1fr)_auto] gap-0 p-0 sm:max-w-[680px]">
        <DialogHeader className="p-6 pb-0">
          <DialogTitle>{title}</DialogTitle>
          <DialogDescription>
            Договоры со ссылками на реестр государственных закупок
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
              Назад
            </Button>
            <span className="text-muted-foreground">
              {page} из {totalPages}
            </span>
            <Button
              variant="outline"
              size="sm"
              onClick={() => onPageChange(page + 1)}
              disabled={page >= totalPages}
            >
              Далее
            </Button>
          </div>
        ) : null}
      </DialogContent>
    </Dialog>
  );
}
