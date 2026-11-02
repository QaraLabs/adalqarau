import type { Code } from "@connectrpc/connect";
import { ConnectError } from "@connectrpc/connect";
import { ErrorDetailSchema } from "@proto/shared/v1/shared_pb";

/**
 * A failed API call as the browser sees it. Server functions make the Connect
 * calls, and by default an error crossing that boundary keeps only its message.
 *
 * This is deliberately not a ConnectError: `ConnectError.from` keeps treating it
 * as `Code.Unknown`, so the query client's retry and session-refresh rules behave
 * as they did before reasons existed.
 */
export class ApiError extends Error {
  constructor(
    message: string,
    readonly code: Code,
    readonly reason: string | undefined,
  ) {
    super(message);
    this.name = "ApiError";
  }
}

export function toApiError(error: unknown) {
  if (error instanceof ApiError) {
    return error;
  }
  const connectError = ConnectError.from(error);
  // An older backend sends no detail, and proto3 reads a missing field as "".
  const reason = connectError.findDetails(ErrorDetailSchema)[0]?.reason;
  return new ApiError(
    connectError.rawMessage,
    connectError.code,
    reason || undefined,
  );
}
