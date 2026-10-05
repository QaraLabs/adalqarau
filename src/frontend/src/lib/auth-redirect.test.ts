import { describe, expect, it } from "vitest";
import {
  DEFAULT_AUTH_REDIRECT,
  resolveAuthRedirect,
  safeRedirectPath,
} from "./auth-redirect";

describe("safeRedirectPath", () => {
  it.each([
    "/indicators/joint-bidders?year=2024&page=2",
    "/indicators/roadmap-signals?indicator=repeated_need#top",
    "/visualization",
    "/",
  ])("keeps same-origin path %j", (path) => {
    expect(safeRedirectPath(path)).toBe(path);
  });

  it.each([
    undefined,
    null,
    42,
    "",
    "visualization",
    "https://evil.example/path",
    "javascript:alert(1)",
    "//evil.example/path",
    "/\\evil.example",
    "\\\\evil.example",
    "/\nevil",
    "/\tevil",
    "/login",
    "/login?redirect=/visualization",
    "/auth/callback?code=abc",
  ])("rejects %j", (value) => {
    expect(safeRedirectPath(value)).toBeUndefined();
  });

  it("normalizes dot segments without leaving the origin", () => {
    expect(safeRedirectPath("/a/../indicators/super-dumping")).toBe(
      "/indicators/super-dumping",
    );
  });
});

describe("resolveAuthRedirect", () => {
  it("falls back to the dashboard for unsafe or missing targets", () => {
    expect(resolveAuthRedirect(undefined)).toBe(DEFAULT_AUTH_REDIRECT);
    expect(resolveAuthRedirect("//evil.example")).toBe(DEFAULT_AUTH_REDIRECT);
    expect(resolveAuthRedirect("/unloads")).toBe("/unloads");
  });
});
