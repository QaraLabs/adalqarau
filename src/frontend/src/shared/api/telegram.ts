import { createClient } from "@connectrpc/connect";
import { useMutation } from "@tanstack/react-query";
import { toast } from "sonner";
import { TelegramService } from "@/gen/telegram/v1/telegram_pb";
import { m } from "@/paraglide/messages.js";
import { getErrorMessage } from "./errors";
import { transport } from "./transport";

const client = createClient(TelegramService, transport);

export function useConnectTelegram(opts?: { onSuccess?: () => void }) {
  return useMutation({
    mutationFn: (code: string) => client.connect({ code }),
    onSuccess: () => {
      toast.success(m.toast_telegram_connected());
      opts?.onSuccess?.();
    },
    onError: (error) => toast.error(getErrorMessage(error)),
  });
}
