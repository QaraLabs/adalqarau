import { QueryClient, QueryObserver } from "@tanstack/react-query";
import { describe, expect, it } from "vitest";
import {
  isIndicatorAccessVerified,
  privateKey,
  privateViewerScope,
  publicKey,
  resetRoleVaryingQueries,
  visualizationViewerScope,
} from "./query-keys";

describe("viewer-scoped query keys", () => {
  it("is stable across role and region ordering", () => {
    expect(
      privateViewerScope({
        username: "analyst",
        roles: [2, 1],
        regions: [3, 1],
      }),
    ).toEqual(
      privateViewerScope({
        username: "analyst",
        roles: [1, 2],
        regions: [1, 3],
      }),
    );
  });

  it("varies across identity, role, region, feature flag, and access state", () => {
    const admin = { username: "admin", roles: [2], regions: [] };
    const enabledFlag = [{ indicator: 9, accessible: true }];
    const baseline = visualizationViewerScope(
      admin,
      true,
      enabledFlag,
      "ready",
    );
    const variants = [
      visualizationViewerScope(
        { ...admin, username: "other-admin" },
        true,
        enabledFlag,
        "ready",
      ),
      visualizationViewerScope(
        { ...admin, roles: [1] },
        false,
        enabledFlag,
        "ready",
      ),
      visualizationViewerScope(
        { ...admin, regions: [1] },
        true,
        enabledFlag,
        "ready",
      ),
      visualizationViewerScope(
        admin,
        true,
        [{ indicator: 9, accessible: false }],
        "ready",
      ),
      visualizationViewerScope(admin, true, undefined, "pending"),
      visualizationViewerScope(admin, true, undefined, "error"),
      visualizationViewerScope(admin, true, enabledFlag, "ready", 2, 1),
      visualizationViewerScope(admin, true, enabledFlag, "ready", 1, 2),
    ];

    for (const variant of variants) {
      expect(variant).not.toEqual(baseline);
    }
  });

  it("fails closed while retained access data refetches and after a background error", async () => {
    const queryClient = new QueryClient({
      defaultOptions: { queries: { retry: false } },
    });
    const queryKey = privateKey("risk-indicators", "access-flags", "admin");
    queryClient.setQueryData(queryKey, { flags: [{ indicator: 9 }] });

    let rejectRefetch: (error: Error) => void = () => undefined;
    const refetch = queryClient.fetchQuery({
      queryKey,
      queryFn: () =>
        new Promise<never>((_resolve, reject) => {
          rejectRefetch = reject;
        }),
      staleTime: 0,
    });
    const fetching = queryClient.getQueryState(queryKey);
    expect(fetching?.data).toEqual({ flags: [{ indicator: 9 }] });
    expect(fetching?.fetchStatus).toBe("fetching");
    expect(isIndicatorAccessVerified(fetching!)).toBe(false);

    rejectRefetch(new Error("metadata unavailable"));
    await expect(refetch).rejects.toThrow("metadata unavailable");
    const failed = queryClient.getQueryState(queryKey);
    expect(failed?.data).toEqual({ flags: [{ indicator: 9 }] });
    expect(failed?.status).toBe("error");
    expect(isIndicatorAccessVerified(failed!)).toBe(false);
  });

  it("does not reuse a protected A payload after A to B to A access revisions", async () => {
    const queryClient = new QueryClient({
      defaultOptions: { queries: { retry: false } },
    });
    const admin = { username: "admin", roles: [2], regions: [] };
    const enabledFlag = [{ indicator: 9, accessible: true }];
    let calls = 0;
    const fetchProtected = (accessRevision: number) =>
      queryClient.fetchQuery({
        queryKey: privateKey(
          "viz",
          "indicators-by-year",
          visualizationViewerScope(
            admin,
            true,
            enabledFlag,
            "ready",
            1,
            accessRevision,
          ),
        ),
        queryFn: () => ({ revision: ++calls }),
        staleTime: Infinity,
      });

    await expect(fetchProtected(1)).resolves.toEqual({ revision: 1 });
    const disabledScope = visualizationViewerScope(
      admin,
      true,
      [{ indicator: 9, accessible: false }],
      "ready",
      1,
      2,
    );
    expect(disabledScope.indicatorAccess).toEqual(
      expect.objectContaining({ revision: 2 }),
    );
    await expect(fetchProtected(3)).resolves.toEqual({ revision: 2 });
    expect(calls).toBe(2);
  });

  it("fetches Home data again across A to B to A viewer and access revisions", async () => {
    const queryClient = new QueryClient({
      defaultOptions: { queries: { retry: false } },
    });
    const enabledFlag = [{ indicator: 9, accessible: true }];
    let calls = 0;
    const fetchHome = (
      username: string,
      sessionRevision: number,
      accessRevision: number,
    ) =>
      queryClient.fetchQuery({
        queryKey: privateKey(
          "home",
          "my-tasks",
          10,
          visualizationViewerScope(
            { username, roles: [2], regions: [1] },
            true,
            enabledFlag,
            "ready",
            sessionRevision,
            accessRevision,
          ),
        ),
        queryFn: () => ({ request: ++calls, username }),
        staleTime: Infinity,
      });

    await expect(fetchHome("admin-a", 1, 1)).resolves.toEqual({
      request: 1,
      username: "admin-a",
    });
    await expect(fetchHome("admin-b", 1, 1)).resolves.toEqual({
      request: 2,
      username: "admin-b",
    });
    await expect(fetchHome("admin-a", 2, 2)).resolves.toEqual({
      request: 3,
      username: "admin-a",
    });
    expect(calls).toBe(3);
  });

  it("immediately drops retained Home rows when access becomes pending or errors", () => {
    const queryClient = new QueryClient();
    const user = { username: "admin", roles: [2], regions: [1] };
    const readyKey = privateKey(
      "home",
      "recent-decisions",
      10,
      visualizationViewerScope(
        user,
        true,
        [{ indicator: 9, accessible: true }],
        "ready",
        1,
        1,
      ),
    );
    queryClient.setQueryData(readyKey, { items: ["protected-row"] });
    const observer = new QueryObserver(queryClient, {
      queryKey: readyKey,
      queryFn: () => Promise.resolve({ items: ["protected-row"] }),
      enabled: false,
    });
    expect(observer.getCurrentResult().data).toEqual({
      items: ["protected-row"],
    });

    for (const accessState of ["pending", "error"] as const) {
      observer.setOptions({
        queryKey: privateKey(
          "home",
          "recent-decisions",
          10,
          visualizationViewerScope(user, true, undefined, accessState, 1, 0),
        ),
        queryFn: () => Promise.resolve({ items: [] }),
        enabled: false,
      });
      expect(observer.getCurrentResult().data).toBeUndefined();
    }
  });

  it("resets role-varying private caches while preserving public visualization data", () => {
    const queryClient = new QueryClient();
    const homeKey = privateKey("home", "my-tasks", "scope");
    const visualizationKey = privateKey("viz", "company-graph", "scope");
    const accessKey = privateKey("risk-indicators", "access-flags", "scope");
    const publicVisualizationKey = publicKey("viz", "indicators-by-year");
    queryClient.setQueryData(homeKey, "home");
    queryClient.setQueryData(visualizationKey, "private visualization");
    queryClient.setQueryData(accessKey, "access");
    queryClient.setQueryData(publicVisualizationKey, "public visualization");
    const observer = new QueryObserver(queryClient, {
      queryKey: homeKey,
      queryFn: () => Promise.resolve("home"),
      enabled: false,
    });
    const unsubscribe = observer.subscribe(() => undefined);
    expect(observer.getCurrentResult().data).toBe("home");

    resetRoleVaryingQueries(queryClient);

    expect(queryClient.getQueryData(homeKey)).toBeUndefined();
    expect(observer.getCurrentResult().data).toBeUndefined();
    expect(queryClient.getQueryData(visualizationKey)).toBeUndefined();
    expect(queryClient.getQueryData(accessKey)).toBeUndefined();
    expect(queryClient.getQueryData(publicVisualizationKey)).toBe(
      "public visualization",
    );
    unsubscribe();
  });
});
