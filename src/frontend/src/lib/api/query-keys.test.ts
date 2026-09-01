import { QueryClient } from "@tanstack/react-query";
import { describe, expect, it } from "vitest";
import {
  privateKey,
  privateViewerScope,
  publicKey,
  resetRoleVaryingQueries,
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

  it("resets role-varying data without removing public caches", () => {
    const queryClient = new QueryClient();
    const homeKey = privateKey("home", "tasks");
    const visualizationKey = privateKey("viz", "summary");
    const publicVisualizationKey = publicKey("viz", "summary");
    queryClient.setQueryData(homeKey, "private home");
    queryClient.setQueryData(visualizationKey, "private visualization");
    queryClient.setQueryData(publicVisualizationKey, "public visualization");

    resetRoleVaryingQueries(queryClient);

    expect(queryClient.getQueryData(homeKey)).toBeUndefined();
    expect(queryClient.getQueryData(visualizationKey)).toBeUndefined();
    expect(queryClient.getQueryData(publicVisualizationKey)).toBe(
      "public visualization",
    );
  });
});
