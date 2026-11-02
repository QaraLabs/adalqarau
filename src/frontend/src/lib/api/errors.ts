import { Code } from "@connectrpc/connect";
import { m } from "@/paraglide/messages.js";
import { toApiError } from "./api-error";
import { ERROR_REASON_MESSAGES } from "./error-reasons";

const CODE_MESSAGES: Partial<Record<Code, () => string>> = {
  [Code.Canceled]: m.error_code_canceled,
  [Code.InvalidArgument]: m.error_code_invalid_argument,
  [Code.NotFound]: m.error_code_not_found,
  [Code.AlreadyExists]: m.error_code_already_exists,
  [Code.PermissionDenied]: m.error_code_permission_denied,
  [Code.Unauthenticated]: m.error_code_unauthenticated,
  [Code.Internal]: m.error_code_internal,
};

/**
 * Text to show for a failed call. The backend deploys separately, so a reason
 * this build does not know gets a generic message for the code, and a response
 * without a reason, as an older backend sends, shows the server message.
 */
export function getErrorMessage(error: unknown, fallback = m.toast_error()) {
  const { code, message, reason } = toApiError(error);
  if (!reason) {
    return message || fallback;
  }
  const localized = ERROR_REASON_MESSAGES.get(reason) ?? CODE_MESSAGES[code];
  return localized?.() ?? fallback;
}
