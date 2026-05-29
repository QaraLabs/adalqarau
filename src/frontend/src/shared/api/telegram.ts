import { createClient } from "@connectrpc/connect";
import { useMutation } from "@tanstack/react-query";
import { toast } from "sonner";
import { TelegramService } from "@/gen/telegram/v1/telegram_pb";
import { t } from "@/lib/i18n";
import { getErrorMessage } from "./errors";
import { transport } from "./transport";

const client = createClient(TelegramService, transport);

export function useConnectTelegram(opts?: { onSuccess?: () => void }) {
  return useMutation({
    mutationFn: (code: string) => client.connect({ code }),
    onSuccess: () => {
      toast.success(t("toast.telegramConnected"));
      opts?.onSuccess?.();
    },
    onError: (error) => toast.error(getErrorMessage(error)),
  });
}
