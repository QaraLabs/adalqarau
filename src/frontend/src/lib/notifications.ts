import { toast } from "sonner";

type ReadyNotification = {
  title: string;
  description: string;
  actionLabel?: string;
  onAction?: () => void;
};

export function notifyReady({
  title,
  description,
  actionLabel,
  onAction,
}: ReadyNotification) {
  toast.success(title, {
    description,
    action:
      actionLabel && onAction
        ? {
            label: actionLabel,
            onClick: onAction,
          }
        : undefined,
  });

  if (
    typeof window === "undefined" ||
    typeof Notification === "undefined" ||
    document.visibilityState === "visible" ||
    Notification.permission !== "granted"
  ) {
    return;
  }

  const notification = new Notification(title, {
    body: description,
  });

  if (onAction) {
    notification.onclick = () => {
      window.focus();
      onAction();
      notification.close();
    };
  }
}
