import { MoreHorizontal } from "lucide-react";
import { useState } from "react";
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

  const canReturnToReview = currentStatus !== IndicatorStatus.IN_REVIEW;

  return (
    <>
      <DropdownMenu modal={false}>
        <DropdownMenuTrigger asChild>
          <Button
            size="icon-sm"
            variant="secondary"
            disabled={disabled}
            aria-label="Действия"
          >
            <MoreHorizontal className="h-4 w-4" />
          </Button>
        </DropdownMenuTrigger>
        <DropdownMenuContent align="end" className="w-44">
          {currentStatus !== IndicatorStatus.IN_PROGRESS && (
            <DropdownMenuItem
              onClick={() => onStatusChange(IndicatorStatus.IN_PROGRESS)}
            >
              В работу
            </DropdownMenuItem>
          )}
          <DropdownMenuItem
            onClick={() => setPendingStatus(IndicatorStatus.DONE)}
          >
            Решено
          </DropdownMenuItem>
          <DropdownMenuItem
            variant="destructive"
            onClick={() => setPendingStatus(IndicatorStatus.CANCELLED)}
          >
            Отменить
          </DropdownMenuItem>
          {canReturnToReview && (
            <>
              <DropdownMenuSeparator />
              <DropdownMenuItem
                onClick={() => onStatusChange(IndicatorStatus.IN_REVIEW)}
              >
                На рассмотрение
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
            <DialogTitle>Укажите причину</DialogTitle>
            <DialogDescription>
              Опишите почему вы решили изменить статус данного индикатора
            </DialogDescription>
          </DialogHeader>
          <div className="space-y-2 py-1">
            <p className="text-sm font-medium">Причина</p>
            <Input
              placeholder="Укажите причину..."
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
                pendingStatus === IndicatorStatus.DONE
                  ? "bg-green-600 text-white hover:bg-green-700"
                  : "bg-red-600 text-white hover:bg-red-700"
              }
            >
              Сохранить
            </Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>
    </>
  );
}
