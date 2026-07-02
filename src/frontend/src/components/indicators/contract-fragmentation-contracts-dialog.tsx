import { Files } from "lucide-react";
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
import { m } from "@/paraglide/messages.js";
import { ContractLink } from "./contract-link";

type FragmentationContractRow = {
  id: bigint | number | string;
  contractNumberSys?: string | null;
  contractDate?: string | null;
  contractSum?: number | bigint | null;
};

export function ContractFragmentationContractsDialog({
  contracts,
}: {
  contracts: FragmentationContractRow[];
}) {
  return (
    <Dialog>
      <DialogTrigger asChild>
        <Button variant="outline" size="sm" className="gap-1.5">
          <Files className="h-3.5 w-3.5" />
          {m.public_indicators_contracts()} ({contracts.length})
        </Button>
      </DialogTrigger>
      <DialogContent className="grid max-h-[90dvh] grid-rows-[auto_minmax(0,1fr)] gap-0 p-0 sm:max-w-[680px]">
        <DialogHeader className="p-6 pb-0">
          <DialogTitle>{m.fragmentation_contracts_title()}</DialogTitle>
          <DialogDescription>
            {m.fragmentation_contracts_description()}
          </DialogDescription>
        </DialogHeader>
        <div className="overflow-y-auto px-6 py-4">
          {!contracts.length ? (
            <p className="py-8 text-center text-sm text-muted-foreground">
              {m.related_contracts_empty()}
            </p>
          ) : (
            <div className="divide-y rounded-md border">
              {contracts.map((contract) => (
                <div
                  key={String(contract.id)}
                  className="grid gap-2 p-4 sm:grid-cols-[1fr_auto]"
                >
                  <div className="min-w-0">
                    <ContractLink
                      id={contract.id}
                      label={contract.contractNumberSys || String(contract.id)}
                      className="font-medium"
                    />
                    <p className="mt-1 text-xs text-muted-foreground">
                      ID: {String(contract.id)} ·{" "}
                      {formatDate(contract.contractDate, "D MMMM YYYY")}
                    </p>
                  </div>
                  <p className="text-sm font-medium tabular-nums">
                    {formatCurrency(contract.contractSum)}
                  </p>
                </div>
              ))}
            </div>
          )}
        </div>
      </DialogContent>
    </Dialog>
  );
}
