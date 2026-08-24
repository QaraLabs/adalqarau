import { Files } from "lucide-react";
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
import { m } from "@/paraglide/messages.js";

export function ContractIdsDialog({
  contractIds,
}: {
  contractIds: (bigint | number | string)[];
}) {
  if (!contractIds.length) return <>—</>;

  return (
    <Dialog>
      <DialogTrigger asChild>
        <Button variant="outline" size="sm">
          <Files data-icon="inline-start" />
          {m.risk_indicator_contracts_count({ count: contractIds.length })}
        </Button>
      </DialogTrigger>
      <DialogContent className="grid max-h-[85dvh] grid-rows-[auto_minmax(0,1fr)] gap-0 p-0 sm:max-w-lg">
        <DialogHeader className="p-6 pb-0">
          <DialogTitle>{m.risk_indicator_contracts()}</DialogTitle>
          <DialogDescription>
            {m.related_contracts_description()}
          </DialogDescription>
        </DialogHeader>
        <div className="flex flex-wrap gap-2 overflow-y-auto px-6 py-4">
          {contractIds.map((id) => (
            <ContractLink key={String(id)} id={id} />
          ))}
        </div>
      </DialogContent>
    </Dialog>
  );
}
