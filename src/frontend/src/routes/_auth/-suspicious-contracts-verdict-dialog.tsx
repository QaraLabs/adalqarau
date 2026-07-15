import { EmptyState } from "@/components/data-state";
import { Button } from "@/components/ui/button";
import { Checkbox } from "@/components/ui/checkbox";
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog";
import { Label } from "@/components/ui/label";
import { Textarea } from "@/components/ui/textarea";
import type { SuspiciousContract } from "@/lib/api/suspicious-contracts";
import { ContractVerdict } from "@/lib/api/suspicious-contracts";
import type { SuspiciousContractsCopy } from "./-suspicious-contracts.copy";
import {
  formatContribution,
  formatPrecision,
  getFactorLabel,
} from "./-suspicious-contracts.view-model";

export type VerdictDialogState = {
  contract: SuspiciousContract;
  verdict: ContractVerdict;
} | null;

export type SuspiciousContractsVerdictViewModel = {
  copy: SuspiciousContractsCopy;
  dialog: VerdictDialogState;
  comment: string;
  indicatorSelection: Record<string, boolean>;
  isPending: boolean;
};

type SuspiciousContractsVerdictActions = {
  close: () => void;
  setComment: (comment: string) => void;
  setIndicatorSelected: (indicator: string, selected: boolean) => void;
  submit: () => void;
};

export function SuspiciousContractsVerdictDialog({
  view,
  actions,
}: {
  view: SuspiciousContractsVerdictViewModel;
  actions: SuspiciousContractsVerdictActions;
}) {
  const { copy, dialog, comment, indicatorSelection, isPending } = view;
  const verdictFactors = dialog
    ? dialog.contract.factorBreakdowns.filter(
        (factor) => factor.value > 0 || factor.contribution > 0,
      )
    : [];

  return (
    <Dialog
      open={!!dialog}
      onOpenChange={(open) => {
        if (!open) actions.close();
      }}
    >
      <DialogContent className="max-w-xl">
        <DialogHeader>
          <DialogTitle>
            {dialog?.verdict === ContractVerdict.DONE
              ? copy.markDone
              : copy.markCancelled}
          </DialogTitle>
          <DialogDescription>
            {dialog?.contract.contractNumber ||
              (dialog ? String(dialog.contract.contractId) : "")}
          </DialogDescription>
        </DialogHeader>

        <div className="space-y-4">
          <div className="space-y-2">
            <Label>{copy.indicatorsQuestion}</Label>
            {verdictFactors.length === 0 ? (
              <EmptyState title={copy.noActiveFactors} />
            ) : (
              <div className="space-y-2 rounded-lg border px-3 py-3">
                {verdictFactors.map((factor) => (
                  <label
                    key={factor.factor}
                    className="flex items-start gap-3 rounded-md px-2 py-1.5 hover:bg-muted/50"
                  >
                    <Checkbox
                      checked={indicatorSelection[factor.factor] ?? false}
                      onCheckedChange={(checked) =>
                        actions.setIndicatorSelected(
                          factor.factor,
                          checked === true,
                        )
                      }
                    />
                    <div className="space-y-1">
                      <div className="text-sm font-medium">
                        {getFactorLabel(factor.factor, copy)}
                      </div>
                      <div className="flex flex-wrap gap-2 text-xs text-muted-foreground">
                        <span>
                          {copy.contributionShort(
                            formatContribution(factor.contribution),
                          )}
                        </span>
                        <span>
                          {copy.precision(formatPrecision(factor.precision))}
                        </span>
                      </div>
                    </div>
                  </label>
                ))}
              </div>
            )}
          </div>

          <div className="space-y-2">
            <Label htmlFor="verdict-comment">{copy.comment}</Label>
            <Textarea
              id="verdict-comment"
              value={comment}
              onChange={(event) => actions.setComment(event.target.value)}
              placeholder={copy.commentPlaceholder}
              rows={4}
            />
          </div>
        </div>

        <DialogFooter>
          <Button variant="outline" onClick={actions.close}>
            {copy.cancel}
          </Button>
          <Button onClick={actions.submit} disabled={isPending}>
            {isPending
              ? copy.saving
              : dialog?.verdict === ContractVerdict.DONE
                ? copy.saveDone
                : copy.saveCancelled}
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  );
}
