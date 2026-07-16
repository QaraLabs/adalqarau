import type { QueryClient } from "@tanstack/react-query";

export function privateKey<const T extends readonly unknown[]>(...key: T) {
  return ["private", ...key] as const;
}

export function publicKey<const T extends readonly unknown[]>(...key: T) {
  return ["public", ...key] as const;
}

export function resetRoleVaryingQueries(queryClient: QueryClient) {
  void queryClient.resetQueries({ queryKey: privateKey("home") });
  void queryClient.resetQueries({ queryKey: privateKey("viz") });
  void queryClient.resetQueries({
    queryKey: privateKey("risk-indicators", "access-flags"),
  });
}

type ViewerIdentity = {
  username: string;
  roles?: readonly number[];
  regions?: readonly number[];
};

type ViewerAccessFlag = {
  indicator?: number | string;
  accessible?: boolean;
};

type IndicatorAccessQueryState = {
  data?: unknown;
  fetchStatus: "fetching" | "paused" | "idle";
  status: "pending" | "error" | "success";
};

export function isIndicatorAccessVerified(state: IndicatorAccessQueryState) {
  return (
    state.data != null &&
    state.status === "success" &&
    state.fetchStatus === "idle"
  );
}

export function privateViewerScope(
  user: ViewerIdentity | null | undefined,
  sessionRevision = 0,
) {
  return {
    username: user?.username ?? "anonymous",
    roles: [...(user?.roles ?? [])].sort((left, right) => left - right),
    regions: [...(user?.regions ?? [])].sort((left, right) => left - right),
    sessionRevision,
  };
}

export function visualizationViewerScope(
  user: ViewerIdentity | null | undefined,
  isAdmin: boolean,
  flags: readonly ViewerAccessFlag[] | undefined,
  accessState: "pending" | "error" | "ready",
  sessionRevision = 0,
  accessRevision = 0,
) {
  return {
    viewer: privateViewerScope(user, sessionRevision),
    indicatorAccess: isAdmin
      ? {
          state: accessState,
          revision: accessRevision,
          flags:
            flags
              ?.map((flag) => ({
                indicator: String(flag.indicator ?? ""),
                accessible: flag.accessible === true,
              }))
              .sort((left, right) =>
                left.indicator.localeCompare(right.indicator),
              ) ?? [],
        }
      : "not-admin",
  };
}
