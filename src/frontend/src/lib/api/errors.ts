import { ConnectError } from "@connectrpc/connect";
import { m } from "@/paraglide/messages.js";

export function getErrorMessage(error: unknown, fallback = m.toast_error()) {
  const connectError =
    error instanceof ConnectError ? error : ConnectError.from(error);
  return connectError.rawMessage || connectError.message || fallback;
}
