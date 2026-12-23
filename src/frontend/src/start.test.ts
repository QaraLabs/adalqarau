import { describe, expect, it, vi } from "vitest";
import { startInstance } from "./start";

const url = "https://app.example.test/_serverFn/abc";

/** Runs the request middleware and tells whether the request went through. */
async function passes(
  headers: Record<string, string>,
  handlerType = "serverFn",
) {
  const { requestMiddleware = [] } = await startInstance.getOptions();
  const next = vi.fn(() => Promise.resolve({}));
  let response: unknown;
  for (const middleware of requestMiddleware) {
    response = await middleware.options.server?.({
      request: new Request(url, { method: "POST", headers }),
      handlerType,
      next,
    } as never);
  }
  if (next.mock.calls.length === 0) {
    expect((response as Response).status).toBe(403);
  }
  return next.mock.calls.length === 1;
}

describe("requests to server functions", () => {
  it.each([
    ["the page itself", { "Sec-Fetch-Site": "same-origin" }, true],
    ["another site", { "Sec-Fetch-Site": "cross-site" }, false],
    ["another host of the domain", { "Sec-Fetch-Site": "same-site" }, false],
    ["the address bar or a link", { "Sec-Fetch-Site": "none" }, false],
    [
      "the page in a browser without fetch metadata",
      { Origin: "https://app.example.test" },
      true,
    ],
    [
      "another host without fetch metadata",
      { Origin: "https://other.example.test" },
      false,
    ],
    ["an unknown source", {}, false],
  ] as [string, Record<string, string>, boolean][])(
    "from %s",
    async (_name, headers, allowed) => {
      expect(await passes(headers)).toBe(allowed);
    },
  );
});

it("leaves page requests from other sites alone", async () => {
  expect(await passes({ "Sec-Fetch-Site": "cross-site" }, "router")).toBe(true);
});
