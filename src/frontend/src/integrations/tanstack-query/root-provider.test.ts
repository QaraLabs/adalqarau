import { describe, expect, it } from "vitest";
import { getRouter } from "../../router";
import { getContext } from "./root-provider";

describe("server QueryClient isolation", () => {
  it("creates a fresh QueryClient for each server router", () => {
    const first = getRouter();
    const second = getRouter();

    expect(second.options.context.queryClient).not.toBe(
      first.options.context.queryClient,
    );
  });

  it("does not share private cache values between server routers", () => {
    const first = getRouter();
    const second = getRouter();
    const sessionKey = ["private", "session"];

    first.options.context.queryClient.setQueryData(sessionKey, {
      userId: "request-a",
    });

    expect(
      second.options.context.queryClient.getQueryData(sessionKey),
    ).toBeUndefined();
  });

  it("keeps the configured QueryClient defaults", () => {
    const { queryClient } = getContext();
    const { queries, mutations } = queryClient.getDefaultOptions();

    expect(queries?.staleTime).toBe(30_000);
    expect(queries?.gcTime).toBe(5 * 60_000);
    expect(queries?.refetchOnWindowFocus).toBe(false);
    expect(queries?.refetchOnReconnect).toBe(true);
    expect(mutations?.retry).toBe(false);
  });
});
