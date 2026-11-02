import { ConnectError } from "@connectrpc/connect";
import { createSerializationAdapter } from "@tanstack/react-router";
import { ApiError, toApiError } from "./api-error";

export const connectErrorAdapter = createSerializationAdapter({
  key: "connect-error",
  test: (value): value is ApiError | ConnectError =>
    value instanceof ApiError || value instanceof ConnectError,
  toSerializable: (error) => {
    const { code, message, reason } = toApiError(error);
    return { code, message, reason };
  },
  fromSerializable: ({ code, message, reason }) =>
    new ApiError(message, code, reason),
});
