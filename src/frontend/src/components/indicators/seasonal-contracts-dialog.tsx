import type { SeasonalContractEvidence } from "@proto/risk_indicators/v1/risk_indicators_pb";
import { useState } from "react";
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
import { formatCurrency, formatDate } from "@/lib/formatters";
import * as m from "@/paraglide/messages.js";

function ContractPayments({
  contract,
}: {
  contract: SeasonalContractEvidence;
}) {
  return (
    <div className="rounded-md border p-3">
      <div className="flex flex-wrap items-center gap-2 text-sm font-medium">
        <ContractLink id={contract.contractId} />
        {contract.contractNumberSys ? (
          <span>№ {contract.contractNumberSys}</span>
        ) : null}
        <span>{formatCurrency(contract.paymentSum)}</span>
      </div>
      <div className="mt-2 space-y-1 text-xs text-muted-foreground">
        {contract.payments.map((payment, index) => (
          <div key={`${payment.date}-${index}`}>
            {formatCurrency(payment.sum)} · {formatDate(payment.date)}
          </div>
        ))}
      </div>
    </div>
  );
}

export function SeasonalContractsCell({
  contracts,
}: {
  contracts: SeasonalContractEvidence[];
}) {
  const [open, setOpen] = useState(false);
  if (contracts.length === 0) return <>—</>;
  if (contracts.length === 1)
    return <ContractPayments contract={contracts[0]} />;
  return (
    <Dialog open={open} onOpenChange={setOpen}>
      <DialogTrigger asChild>
        <Button variant="link" className="h-auto p-0">
          {m.risk_indicator_contracts_count({ count: contracts.length })}
        </Button>
      </DialogTrigger>
      <DialogContent className="max-h-[85vh] max-w-3xl overflow-y-auto">
        <DialogHeader>
          <DialogTitle>
            {m.risk_indicator_contract_payments_title()}
          </DialogTitle>
          <DialogDescription>
            {m.risk_indicator_contract_payments_description()}
          </DialogDescription>
        </DialogHeader>
        <div className="space-y-3">
          {contracts.map((contract) => (
            <ContractPayments
              key={contract.contractId.toString()}
              contract={contract}
            />
          ))}
        </div>
      </DialogContent>
    </Dialog>
  );
}
