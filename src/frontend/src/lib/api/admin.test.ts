import type { z } from "zod";
import { create } from "@bufbuild/protobuf";
import {
  GetCompanyReportsResponseSchema,
  GetUnloadsResponseSchema,
  ListSyncTasksResponseSchema,
} from "@proto/admin/v1/admin_pb";
import {
  QueryClient,
  QueryClientProvider,
  QueryObserver,
} from "@tanstack/react-query";
import { createElement } from "react";
import { renderToString } from "react-dom/server";
import { beforeEach, describe, expect, it, vi } from "vitest";
import {
  getAdminCompanyReportsFn,
  getAdminUnloadsFn,
  listDeadLetterSyncTasksFn,
  useAdminCompanyReports,
  useAdminUnloads,
  useClearAllExports,
  useDeleteCompanyReport,
  useDeleteUnload,
  useDeadLetterSyncTasks,
} from "./admin";
import { privateKey } from "./query-keys";

const rpc = vi.hoisted(() => ({
  getUnloads: vi.fn(),
  getCompanyReports: vi.fn(),
  deleteUnload: vi.fn(),
  deleteCompanyReport: vi.fn(),
  clearAllExports: vi.fn(),
  listSyncTasks: vi.fn(),
}));
vi.mock("./transport", () => ({ createGoClient: () => rpc }));
vi.mock("sonner", () => ({ toast: { success: vi.fn(), error: vi.fn() } }));
vi.mock("@tanstack/react-start", () => ({
  useServerFn: (fn: unknown) => fn,
  createServerFn: () => {
    let schema: z.ZodType | undefined;
    const builder = {
      validator(value: z.ZodType) {
        schema = value;
        return builder;
      },
      handler(fn: (input: { data: unknown }) => unknown) {
        return async (input?: { data: unknown }) =>
          await fn({ data: schema ? schema.parse(input?.data) : input?.data });
      },
    };
    return builder;
  },
}));

function renderHook<T>(client: QueryClient, hook: () => T): T {
  const result: { current?: T } = {};
  function Probe() {
    result.current = hook();
    return null;
  }
  renderToString(
    createElement(QueryClientProvider, { client }, createElement(Probe)),
  );
  if (result.current === undefined) throw new Error("Hook did not render");
  return result.current;
}

describe("admin export pagination", () => {
  beforeEach(() => vi.resetAllMocks());

  it("loads the 101st export with independent page keys and refreshes the selected page after deletion", async () => {
    let count = 101;
    rpc.getUnloads.mockImplementation(({ pagination: { page, limit } }) =>
      create(GetUnloadsResponseSchema, {
        unloads: Array.from(
          { length: Math.max(0, Math.min(limit, count - (page - 1) * limit)) },
          (_, index) => ({ id: BigInt((page - 1) * limit + index + 1) }),
        ),
        page: {
          currentPage: page,
          currentLimit: limit,
          totalPages: Math.ceil(count / limit),
          totalCount: count,
        },
      }),
    );
    rpc.getCompanyReports.mockImplementation(
      ({ pagination: { page, limit } }) =>
        create(GetCompanyReportsResponseSchema, {
          reports: [{ id: BigInt((page - 1) * limit + 1) }],
          page: {
            currentPage: page,
            totalPages: 2,
            totalCount: 101,
            currentLimit: limit,
          },
        }),
    );
    const client = new QueryClient({
      defaultOptions: { queries: { retry: false } },
    });
    renderHook(client, () => {
      useAdminUnloads(1);
      useAdminUnloads(2);
      useAdminCompanyReports(1);
      useAdminCompanyReports(2);
      return null;
    });
    const queries = client.getQueryCache().getAll();
    expect(queries).toHaveLength(4);
    for (const query of queries) await query.fetch();
    expect(
      client.getQueryData(privateKey("admin", "unloads", 2)),
    ).toMatchObject({ unloads: [{ id: 101n }] });
    expect(
      client.getQueryData(privateKey("admin", "company-reports", 2)),
    ).toMatchObject({ reports: [{ id: 101n }] });
    expect(rpc.getUnloads).toHaveBeenCalledWith({
      pagination: { page: 2, limit: 100 },
    });
    expect(rpc.getCompanyReports).toHaveBeenCalledWith({
      pagination: { page: 1, limit: 100 },
    });

    const currentQuery = client
      .getQueryCache()
      .find({ queryKey: privateKey("admin", "unloads", 2) });
    if (!currentQuery) throw new Error("Missing current page");
    const observer = new QueryObserver(client, {
      ...currentQuery.options,
      queryKey: currentQuery.queryKey,
      staleTime: Infinity,
    });
    const unsubscribe = observer.subscribe(() => {});
    rpc.deleteUnload.mockImplementation(() => {
      count--;
      return {};
    });
    await renderHook(client, useDeleteUnload).mutateAsync(101n);
    await vi.waitFor(() =>
      expect(observer.getCurrentResult().data).toMatchObject({
        unloads: [],
        page: { totalPages: 1, totalCount: 100 },
      }),
    );
    expect(
      client.getQueryState(privateKey("admin", "unloads", 1))?.isInvalidated,
    ).toBe(true);
    expect(
      client.getQueryState(privateKey("admin", "company-reports", 1))
        ?.isInvalidated,
    ).toBe(false);
    await renderHook(client, useDeleteCompanyReport).mutateAsync(101n);
    expect(
      client.getQueryState(privateKey("admin", "company-reports", 2))
        ?.isInvalidated,
    ).toBe(true);
    await renderHook(client, useClearAllExports).mutateAsync();
    expect(
      client.getQueryState(privateKey("admin", "company-reports", 1))
        ?.isInvalidated,
    ).toBe(true);
    unsubscribe();
    client.clear();
  });

  it("renders accessible pagination controls for both export lists", async () => {
    const { AdminExportsTab } = await import("@/routes/_auth/-admin-tabs");
    const { IndicatorLayout } =
      await import("@/components/indicators/indicator-layout");
    const { m } = await import("@/paraglide/messages.js");
    const client = new QueryClient();
    const page = {
      currentPage: 1,
      currentLimit: 100,
      totalPages: 2,
      totalCount: 101,
    };
    client.setQueryData(
      privateKey("admin", "unloads", 1),
      create(GetUnloadsResponseSchema, { page }),
    );
    client.setQueryData(
      privateKey("admin", "company-reports", 1),
      create(GetCompanyReportsResponseSchema, { page }),
    );
    const html = renderToString(
      createElement(
        QueryClientProvider,
        { client },
        createElement(AdminExportsTab),
      ),
    );
    expect(
      html.match(new RegExp(`aria-label="${m.related_contracts_next()}"`, "g")),
    ).toHaveLength(2);
    expect(
      html.match(
        new RegExp(`aria-label="${m.related_contracts_previous()}"`, "g"),
      ),
    ).toHaveLength(2);
    const lastPage = renderToString(
      createElement(IndicatorLayout.Pagination, {
        page: 2,
        totalPages: 2,
        onPageChange: vi.fn(),
      }),
    );
    expect(lastPage).toContain(`aria-label="${m.related_contracts_next()}"`);
    expect(lastPage.match(/disabled=""/g)).toHaveLength(1);
    expect(
      renderToString(
        createElement(IndicatorLayout.Pagination, {
          page: 1,
          totalPages: 1,
          onPageChange: vi.fn(),
        }),
      ),
    ).toBe("");
    const singlePage = renderToString(
      createElement(IndicatorLayout.Pagination, {
        page: 1,
        totalPages: 1,
        totalCount: 1,
        onPageChange: vi.fn(),
      }),
    );
    expect(singlePage).toContain(`1 ${m.indicator_layout_records()}`);
    expect(singlePage).not.toContain("aria-label");
    client.clear();
  });

  it.each([0, -1, 1.5, 100_001, Infinity, NaN])(
    "rejects invalid page %s before either RPC",
    async (page) => {
      await expect(
        getAdminUnloadsFn({ data: { page, limit: 100 } }),
      ).rejects.toThrow();
      await expect(
        getAdminCompanyReportsFn({ data: { page, limit: 100 } }),
      ).rejects.toThrow();
      expect(rpc.getUnloads).not.toHaveBeenCalled();
      expect(rpc.getCompanyReports).not.toHaveBeenCalled();
    },
  );
});

describe("failed sync task pagination", () => {
  beforeEach(() => vi.resetAllMocks());

  it("fetches later pages under distinct query keys", async () => {
    rpc.listSyncTasks.mockImplementation(({ pagination: { page } }) =>
      create(ListSyncTasksResponseSchema, {
        tasks: [{ id: BigInt((page - 1) * 100 + 1) }],
        page: {
          currentPage: page,
          currentLimit: 100,
          totalPages: 4,
          totalCount: 336,
        },
      }),
    );
    const client = new QueryClient();
    renderHook(client, () => {
      useDeadLetterSyncTasks(1);
      useDeadLetterSyncTasks(4);
      return null;
    });
    for (const query of client.getQueryCache().getAll()) await query.fetch();
    expect(
      client.getQueryData(privateKey("admin", "sync-tasks", "error", 4)),
    ).toMatchObject({ tasks: [{ id: 301n }] });
    expect(rpc.listSyncTasks).toHaveBeenCalledWith({
      pagination: { page: 4, limit: 100 },
      status: "error",
    });
    client.clear();
  });

  it("rejects invalid pages before RPC", async () => {
    await expect(
      listDeadLetterSyncTasksFn({ data: { page: 0, limit: 100 } }),
    ).rejects.toThrow();
    expect(rpc.listSyncTasks).not.toHaveBeenCalled();
  });
});
