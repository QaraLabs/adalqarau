import { useAuth } from "@/lib/auth-context";
import { visualizationViewerScope } from "./query-keys";

export function useRoleVaryingQueryAuthorization() {
  const { isAdmin, sessionRevision, user } = useAuth();

  return {
    ready: true,
    scope: visualizationViewerScope(
      user,
      isAdmin,
      undefined,
      "ready",
      sessionRevision,
      0,
    ),
  };
}
