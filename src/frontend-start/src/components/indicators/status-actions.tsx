import { useState } from "react";
import { Button } from "@/components/ui/button";
import {
  Dialog,
  DialogContent,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog";
import { Textarea } from "@/components/ui/textarea";
import {
  Tooltip,
  TooltipContent,
  TooltipProvider,
  TooltipTrigger,
} from "@/components/ui/tooltip";
import { INDICATOR_STATUS_LABELS } from "@/lib/bindings";
import { IndicatorStatus } from "@/shared/api/proto";

const ASSIGNED_LABELS: Record<number, string> = {
  [IndicatorStatus.IN_PROGRESS]: "Взял в работу",
  [IndicatorStatus.DONE]: "Решил",
  [IndicatorStatus.CANCELLED]: "Отклонил",
};

export const STATUS_COLORS: Record<number, string> = {
  1: "bg-yellow-100 text-yellow-700 dark:bg-yellow-900/30 dark:text-yellow-400",
  2: "bg-blue-100 text-blue-700 dark:bg-blue-900/30 dark:text-blue-400",
  3: "bg-green-100 text-green-700 dark:bg-green-900/30 dark:text-green-400",
  4: "bg-red-100 text-red-700 dark:bg-red-900/30 dark:text-red-400",
};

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
  const badge = (
    <span
      className={`inline-flex rounded px-1.5 py-0.5 text-xs font-medium whitespace-nowrap ${STATUS_COLORS[status] ?? "bg-muted text-muted-foreground"}`}
    >
      {INDICATOR_STATUS_LABELS[status] ?? String(status)}
    </span>
  );
  const assignedLabel = ASSIGNED_LABELS[status];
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

  if (currentStatus === 3 || currentStatus === 4) {
    return (
      <span className="text-xs whitespace-nowrap text-muted-foreground">
        Завершено
      </span>
    );
  }

  return (
    <>
      <div className="flex flex-nowrap items-center gap-1 whitespace-nowrap">
        {currentStatus === 1 && (
          <Button
            size="sm"
            variant="outline"
            className="h-7 text-xs whitespace-nowrap"
            onClick={() => onStatusChange(2)}
            disabled={disabled}
          >
            В работу
          </Button>
        )}
        {currentStatus === 2 && (
          <>
            <Button
              size="sm"
              variant="outline"
              className="h-7 border-green-200 text-xs whitespace-nowrap text-green-600 hover:bg-green-50 dark:border-green-800 dark:text-green-400"
              onClick={() => setPendingStatus(3)}
              disabled={disabled}
            >
              Решено
            </Button>
            <Button
              size="sm"
              variant="outline"
              className="h-7 border-red-200 text-xs whitespace-nowrap text-red-600 hover:bg-red-50 dark:border-red-800 dark:text-red-400"
              onClick={() => setPendingStatus(4)}
              disabled={disabled}
            >
              Отклонить
            </Button>
          </>
        )}
      </div>

      <Dialog
        open={pendingStatus != null}
        onOpenChange={(open) => {
          if (!open) handleCancel();
        }}
      >
        <DialogContent className="max-w-sm">
          <DialogHeader>
            <DialogTitle>
              {pendingStatus === 3
                ? "Подтвердить решение"
                : "Подтвердить отклонение"}
            </DialogTitle>
          </DialogHeader>
          <div className="space-y-2 py-1">
            <p className="text-sm text-muted-foreground">
              Причина (необязательно)
            </p>
            <Textarea
              placeholder="Укажите причину..."
              className="resize-none text-sm"
              rows={3}
              value={reason}
              onChange={(e) => setReason(e.target.value)}
              autoFocus
            />
          </div>
          <DialogFooter>
            <Button variant="outline" onClick={handleCancel}>
              Отмена
            </Button>
            <Button
              onClick={handleConfirm}
              className={
                pendingStatus === 3
                  ? "bg-green-600 text-white hover:bg-green-700"
                  : "bg-red-600 text-white hover:bg-red-700"
              }
            >
              {pendingStatus === 3 ? "Решено" : "Отклонить"}
            </Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>
    </>
  );
}
