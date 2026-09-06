import {
  QueryClient,
  QueryObserver,
  dehydrate,
  hydrate,
} from "@tanstack/react-query";
import { describe, expect, it } from "vitest";
import {
  privateKey,
  privateViewerScope,
  publicKey,
  currentSessionQueryKey,
  privateSessionScope,
  protectPrivateQueryCache,
  visualizationViewerScope,
} from "./query-keys";

describe("query keys", () => {
  it("marks public and private cache namespaces explicitly", () => {
    expect(privateKey("contracts", 7)).toEqual(["private", "contracts", 7]);
    expect(publicKey("catalogue")).toEqual(["public", "catalogue"]);
  });

  it("creates a deterministic viewer scope without mutating auth data", () => {
    const roles = [2, 1];
    const regions = [5, 3];

    expect(
      privateViewerScope({ username: "analyst", roles, regions }, 4),
    ).toEqual({
      username: "analyst",
      roles: [1, 2],
      regions: [3, 5],
      sessionRevision: 4,
    });
    expect(roles).toEqual([2, 1]);
    expect(regions).toEqual([5, 3]);
  });

  it("varies protected visualization scope by access state and revision", () => {
    const user = { username: "admin", roles: [2], regions: [3] };
    const first = visualizationViewerScope(
      user,
      true,
      [
        { indicator: 9, accessible: true },
        { indicator: 2, accessible: false },
      ],
      "ready",
      1,
      1,
    );
    const next = visualizationViewerScope(
      user,
      true,
      [{ indicator: 9, accessible: true }],
      "pending",
      1,
      2,
    );

    expect(first.indicatorAccess).toEqual({
      state: "ready",
      revision: 1,
      flags: [
        { indicator: "2", accessible: false },
        { indicator: "9", accessible: true },
      ],
    });
    expect(next).not.toEqual(first);
    expect(
      visualizationViewerScope(user, false, undefined, "ready").indicatorAccess,
    ).toBe("not-admin");
  });

  it.each([
    { username: "analyst", roles: [1], regions: [3] },
    { username: "analyst", roles: [3], regions: [3, 5] },
    { username: "other", roles: [1], regions: [3, 5] },
    null,
  ])(
    "purges every private domain when an external session update changes access: %j",
    (user) => {
      const client = new QueryClient();
      protectPrivateQueryCache(client);
      client.setQueryData(currentSessionQueryKey, {
        user: { username: "analyst", roles: [1], regions: [3, 5] },
      });
      const domains = [
        "home",
        "viz",
        "company",
        "suspicious",
        "indicators",
        "admin",
      ];
      for (const domain of domains)
        client.setQueryData(privateKey(domain, { page: 1 }), "old data");
      client.setQueryData(publicKey("catalogue"), "public data");

      client.setQueryData(currentSessionQueryKey, { user });

      for (const domain of domains)
        expect(
          client.getQueryData(privateKey(domain, { page: 1 })),
        ).toBeUndefined();
      expect(client.getQueryData(currentSessionQueryKey)).toEqual({ user });
      expect(client.getQueryData(publicKey("catalogue"))).toBe("public data");
      client.clear();
    },
  );

  it("distinguishes a username named anonymous from an unauthenticated session", () => {
    expect(privateSessionScope({ user: { username: "anonymous" } })).not.toBe(
      privateSessionScope(undefined),
    );
  });

  it("keeps cached data and the observer scope on unchanged access, including global empty regions", () => {
    const client = new QueryClient();
    protectPrivateQueryCache(client);
    const session = {
      user: { username: "analyst", roles: [2, 1], regions: [] },
    };
    client.setQueryData(currentSessionQueryKey, session);
    client.setQueryData(privateKey("company"), "data");
    const refreshed = {
      user: { ...session.user, roles: [1, 2], name: "New name" },
    };
    client.setQueryData(currentSessionQueryKey, refreshed);
    expect(client.getQueryData(privateKey("company"))).toBe("data");
    expect(privateSessionScope(session)).toBe(privateSessionScope(refreshed));
    client.clear();
  });

  it("cancels a late old response even when the next viewer uses identical request arguments", async () => {
    const client = new QueryClient();
    protectPrivateQueryCache(client);
    client.setQueryData(currentSessionQueryKey, {
      user: { username: "first", regions: [3, 5] },
    });
    const key = privateKey("indicators", "accelerated-payments", { page: 1 });
    let complete!: (value: string) => void;
    const oldRequest = client
      .fetchQuery({
        queryKey: key,
        queryFn: () =>
          new Promise<string>((resolve) => {
            complete = resolve;
          }),
        staleTime: Infinity,
      })
      .catch(() => "cancelled");
    client.setQueryData(currentSessionQueryKey, {
      user: { username: "first", regions: [3] },
    });
    expect(client.getQueryData(key)).toBeUndefined();
    await client.fetchQuery({
      queryKey: key,
      queryFn: () => Promise.resolve("new authorized data"),
      staleTime: Infinity,
    });
    complete("old broader data");
    expect(await oldRequest).toBe("cancelled");
    expect(client.getQueryData(key)).toBe("new authorized data");
    client.clear();
  });

  it("retains pagination placeholders within a scope and discards them when observers remount", () => {
    const client = new QueryClient();
    protectPrivateQueryCache(client);
    client.setQueryData(currentSessionQueryKey, {
      user: { username: "first" },
    });
    const options = (page: number) => ({
      queryKey: privateKey("suspicious", { page }),
      queryFn: () => Promise.resolve(`page ${page}`),
      placeholderData: (previous: string | undefined) => previous,
      enabled: false,
    });
    client.setQueryData(options(1).queryKey, "old page");
    const observer = new QueryObserver<string>(client, options(1));
    const unsubscribe = observer.subscribe(() => {});
    observer.setOptions(options(2));
    expect(observer.getCurrentResult().data).toBe("old page");
    const previousScope = privateSessionScope(
      client.getQueryData(currentSessionQueryKey),
    );
    client.setQueryData(currentSessionQueryKey, {
      user: { username: "second" },
    });
    expect(
      privateSessionScope(client.getQueryData(currentSessionQueryKey)),
    ).not.toBe(previousScope);
    // AuthProvider keys its subtree by this scope, destroying old observers.
    unsubscribe();
    const nextObserver = new QueryObserver<string>(client, options(2));
    expect(nextObserver.getCurrentResult().data).toBeUndefined();
    nextObserver.destroy();
    client.clear();
  });

  it.each([
    [true, false],
    [false, false],
    [true, true],
    [false, true],
  ])(
    "hydrates request-local SSR data with session first=%s and pending session=%s",
    (sessionFirst, pendingSession) => {
      const server = new QueryClient();
      const browser = new QueryClient();
      protectPrivateQueryCache(server);
      protectPrivateQueryCache(browser);
      if (pendingSession)
        browser
          .getQueryCache()
          .build(browser, { queryKey: currentSessionQueryKey });
      server.setQueryData(currentSessionQueryKey, {
        user: { username: "analyst", regions: [3] },
      });
      server.setQueryData(privateKey("company"), "SSR data");
      const snapshot = dehydrate(server);
      if (!sessionFirst) snapshot.queries.reverse();
      hydrate(browser, snapshot);
      expect(browser.getQueryData(privateKey("company"))).toBe("SSR data");
      browser.setQueryData(currentSessionQueryKey, {
        user: { username: "analyst", regions: [5] },
      });
      expect(browser.getQueryData(privateKey("company"))).toBeUndefined();
      expect(server.getQueryData(privateKey("company"))).toBe("SSR data");
      server.clear();
      browser.clear();
    },
  );

  it("does not reuse data after logout and login as the same user", () => {
    const client = new QueryClient();
    protectPrivateQueryCache(client);
    const session = { user: { username: "analyst", roles: [1], regions: [] } };
    client.setQueryData(currentSessionQueryKey, session);
    client.setQueryData(privateKey("company"), "old login");
    client.clear();
    client.setQueryData(currentSessionQueryKey, session);
    expect(client.getQueryData(privateKey("company"))).toBeUndefined();
    client.clear();
  });
});
