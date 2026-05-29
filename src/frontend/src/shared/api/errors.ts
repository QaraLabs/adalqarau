import { ConnectError } from "@connectrpc/connect";
import { t } from "@/lib/i18n";

export function getErrorMessage(error: unknown, fallback = t("toast.error")) {
  const connectError =
    error instanceof ConnectError ? error : ConnectError.from(error);
  return connectError.rawMessage || connectError.message || fallback;
}
