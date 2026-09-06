import type { QueryClient } from "@tanstack/react-query";

export function privateKey<const T extends readonly unknown[]>(...key: T) {
  return ["private", ...key] as const;
}

export function publicKey<const T extends readonly unknown[]>(...key: T) {
  return ["public", ...key] as const;
}

export const currentSessionQueryKey = privateKey("auth", "session");

// Install once per QueryClient, including request-local clients used during SSR.
export function protectPrivateQueryCache(queryClient: QueryClient) {
  const initialSession = queryClient.getQueryData<{
    user?: ViewerIdentity | null;
  }>(currentSessionQueryKey);
  let initialized = initialSession !== undefined;
  let scope = privateSessionScope(initialSession);
  return queryClient.getQueryCache().subscribe((event) => {
    if (event.query.queryHash !== JSON.stringify(currentSessionQueryKey))
      return;
    const session = queryClient.getQueryData<{ user?: ViewerIdentity | null }>(
      currentSessionQueryKey,
    );
    const nextScope = privateSessionScope(session);
    // The first resolved session establishes the request-consistent SSR baseline,
    // including hydration into a pending session query and either query order.
    if (!initialized && session !== undefined) {
      initialized = true;
      scope = nextScope;
      return;
    }
    if (nextScope === scope) return;
    scope = nextScope;
    // Removal cancels in-flight results and purges even indefinitely fresh data.
    queryClient.removeQueries({
      queryKey: privateKey(),
      predicate: (query) => query.queryHash !== event.query.queryHash,
    });
  });
}

export function privateSessionScope(
  session: { user?: ViewerIdentity | null } | undefined,
) {
  return JSON.stringify(
    session?.user ? privateViewerScope(session.user) : null,
  );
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
