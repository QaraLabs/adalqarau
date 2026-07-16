import { useAuth } from "@/lib/auth-context";
import { useIndicatorAccessFlags } from "./indicators/risk-indicators";
import {
  isIndicatorAccessVerified,
  visualizationViewerScope,
} from "./query-keys";

export function useRoleVaryingQueryAuthorization() {
  const { isAdmin, sessionRevision, user } = useAuth();
  const flagsQuery = useIndicatorAccessFlags();
  const verified = isIndicatorAccessVerified(flagsQuery);
  const accessState = verified
    ? "ready"
    : flagsQuery.isError
      ? "error"
      : "pending";

  return {
    ready: !isAdmin || verified,
    scope: visualizationViewerScope(
      user,
      isAdmin,
      verified ? flagsQuery.data?.flags : undefined,
      accessState,
      sessionRevision,
      verified ? flagsQuery.dataUpdatedAt : 0,
    ),
  };
}
