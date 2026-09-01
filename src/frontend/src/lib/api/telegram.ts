import { TelegramService } from "@proto/telegram/v1/telegram_pb";
import { useMutation } from "@tanstack/react-query";
import { createServerFn, useServerFn } from "@tanstack/react-start";
import { toast } from "sonner";
import { z } from "zod";
import { m } from "@/paraglide/messages.js";
import { getErrorMessage } from "./errors";
import { createGoClient } from "./transport";

export const connectTelegramFn = createServerFn({ method: "POST" })
  .validator(z.object({ code: z.string().trim().min(1).max(100) }))
  .handler(async ({ data }) => {
    const client = createGoClient(TelegramService);
    return client.connect({ code: data.code });
  });

export function useConnectTelegram(opts?: { onSuccess?: () => void }) {
  const connectTelegram = useServerFn(connectTelegramFn);
  return useMutation({
    mutationFn: (code: string) => connectTelegram({ data: { code } }),
    onSuccess: () => {
      toast.success(m.toast_telegram_connected());
      opts?.onSuccess?.();
    },
    onError: (error) => toast.error(getErrorMessage(error)),
  });
}
