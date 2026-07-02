import { MoreHorizontal } from "lucide-react";
import { useState } from "react";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog";
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from "@/components/ui/dropdown-menu";
import { Input } from "@/components/ui/input";
import {
  Tooltip,
  TooltipContent,
  TooltipProvider,
  TooltipTrigger,
} from "@/components/ui/tooltip";
import { IndicatorStatus } from "@/lib/api/proto";
import { useIndicatorStatusLabels } from "@/lib/bindings";
import { cn } from "@/lib/utils";
import { m } from "@/paraglide/messages.js";

function getAssignedStatusLabel(status: number) {
  switch (status) {
    case IndicatorStatus.IN_PROGRESS:
      return m.status_actions_assigned_in_progress();
    case IndicatorStatus.DONE:
      return m.status_actions_assigned_done();
    case IndicatorStatus.CANCELLED:
      return m.status_actions_assigned_cancelled();
    default:
      return undefined;
  }
}

function getStatusBadgeClassName(status: number) {
  switch (status) {
    case IndicatorStatus.IN_REVIEW:
      return "border-sky-500/25 bg-sky-500/10 text-sky-700 dark:text-sky-300";
    case IndicatorStatus.IN_PROGRESS:
      return "border-amber-500/25 bg-amber-500/10 text-amber-700 dark:text-amber-300";
    case IndicatorStatus.DONE:
      return "border-emerald-500/25 bg-emerald-500/10 text-emerald-700 dark:text-emerald-300";
    case IndicatorStatus.CANCELLED:
      return "border-red-500/25 bg-red-500/10 text-red-700 dark:text-red-300";
    default:
      return "border-border bg-muted text-muted-foreground";
  }
}

interface StatusBadgeProps {
  status: number;
  reason?: string;
  assignedToName?: string;
}

export function StatusBadge({
  status,
  reason,
  assignedToName,
}: StatusBadgeProps) {
  const statusLabels = useIndicatorStatusLabels();
  const badge = (
    <Badge
      variant="outline"
      className={cn("font-medium", getStatusBadgeClassName(status))}
    >
      {statusLabels[status] ?? String(status)}
    </Badge>
  );
  const assignedLabel = getAssignedStatusLabel(status);
  const hasTooltip = (assignedLabel && assignedToName) || reason;
  if (!hasTooltip) return badge;
  return (
    <TooltipProvider>
      <Tooltip>
        <TooltipTrigger asChild>{badge}</TooltipTrigger>
        <TooltipContent className="max-w-xs">
          {assignedLabel && assignedToName && (
            <p className="text-xs font-medium">
              {assignedLabel}: {assignedToName}
            </p>
          )}
          {reason && (
            <p className="mt-0.5 text-xs text-muted-foreground">{reason}</p>
          )}
        </TooltipContent>
      </Tooltip>
    </TooltipProvider>
  );
}

interface StatusActionsProps {
  currentStatus: number;
  onStatusChange: (status: number, reason?: string) => void;
  disabled: boolean;
}

export function StatusActions({
  currentStatus,
  onStatusChange,
  disabled,
}: StatusActionsProps) {
  const [pendingStatus, setPendingStatus] = useState<number | null>(null);
  const [reason, setReason] = useState("");

  const handleConfirm = () => {
    if (pendingStatus == null) return;
    onStatusChange(pendingStatus, reason.trim() || undefined);
    setPendingStatus(null);
    setReason("");
  };

  const handleCancel = () => {
    setPendingStatus(null);
    setReason("");
  };

  const canReturnToReview = currentStatus !== IndicatorStatus.IN_REVIEW;

  return (
    <>
      <DropdownMenu modal={false}>
        <DropdownMenuTrigger asChild>
          <Button
            size="icon-sm"
            variant="secondary"
            disabled={disabled}
            aria-label={m.status_actions_actions()}
          >
            <MoreHorizontal data-icon="inline-start" />
          </Button>
        </DropdownMenuTrigger>
        <DropdownMenuContent align="end" className="w-44">
          {currentStatus !== IndicatorStatus.IN_PROGRESS && (
            <DropdownMenuItem
              onClick={() => onStatusChange(IndicatorStatus.IN_PROGRESS)}
            >
              {m.status_actions_in_progress()}
            </DropdownMenuItem>
          )}
          <DropdownMenuItem
            onClick={() => setPendingStatus(IndicatorStatus.DONE)}
          >
            {m.status_done()}
          </DropdownMenuItem>
          <DropdownMenuItem
            variant="destructive"
            onClick={() => setPendingStatus(IndicatorStatus.CANCELLED)}
          >
            {m.status_actions_cancel_status()}
          </DropdownMenuItem>
          {canReturnToReview && (
            <>
              <DropdownMenuSeparator />
              <DropdownMenuItem
                onClick={() => onStatusChange(IndicatorStatus.IN_REVIEW)}
              >
                {m.status_actions_in_review()}
              </DropdownMenuItem>
            </>
          )}
        </DropdownMenuContent>
      </DropdownMenu>

      <Dialog
        open={pendingStatus != null}
        onOpenChange={(open) => {
          if (!open) handleCancel();
        }}
      >
        <DialogContent className="max-w-sm">
          <DialogHeader>
            <DialogTitle>{m.status_actions_reason_title()}</DialogTitle>
            <DialogDescription>
              {m.status_actions_reason_description()}
            </DialogDescription>
          </DialogHeader>
          <div className="space-y-2 py-1">
            <p className="text-sm font-medium">{m.status_actions_reason()}</p>
            <Input
              placeholder={m.status_actions_reason_placeholder()}
              value={reason}
              onChange={(e) => setReason(e.target.value)}
              autoFocus
            />
          </div>
          <DialogFooter>
            <Button variant="outline" onClick={handleCancel}>
              {m.common_cancel()}
            </Button>
            <Button
              onClick={handleConfirm}
              variant={
                pendingStatus === IndicatorStatus.CANCELLED
                  ? "destructive"
                  : "default"
              }
            >
              {m.common_save()}
            </Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>
    </>
  );
}
