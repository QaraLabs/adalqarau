import { ConnectError } from "@connectrpc/connect";

export function getErrorMessage(error: unknown, fallback = "Ошибка") {
  const connectError =
    error instanceof ConnectError ? error : ConnectError.from(error);
  return connectError.rawMessage || connectError.message || fallback;
}
