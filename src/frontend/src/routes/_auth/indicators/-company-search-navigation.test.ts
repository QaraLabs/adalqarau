import { useNavigate } from "@tanstack/react-router";
import { createElement } from "react";
import { renderToStaticMarkup } from "react-dom/server";
import { describe, expect, it, vi } from "vitest";
import { Tabs } from "@/components/ui/tabs";
import { CompanySearchTab } from "./-company-search-list";
import { Route } from "./company-search";

vi.mock(import("@tanstack/react-router"), async (importOriginal) => ({
  ...(await importOriginal()),
  useNavigate: vi.fn(),
}));
vi.mock("@/lib/auth-context", () => ({
  useAuth: () => ({ isAdmin: false }),
}));
vi.mock(import("@/components/ui/tabs"), async (importOriginal) => {
  const actual = await importOriginal();
  return { ...actual, Tabs: vi.fn(actual.Tabs) };
});
vi.mock("./-company-search-list", () => ({
  CompanySearchTab: vi.fn(() => null),
}));
vi.mock("./-company-indicators", () => ({ CompanyIndicatorsTab: () => null }));

describe("company search navigation", () => {
  it("keeps the threshold and active search through company details and back", () => {
    const filters = {
      query: "company",
      page: 4,
      sort: 2,
      indicators: "contractSumIncrease,anomalousPrices,superDumping",
      minimumSignals: 3,
    };
    let search: ReturnType<typeof Route.useSearch> = {
      ...filters,
      tab: "search",
    };
    vi.spyOn(Route, "useSearch").mockImplementation(() => search);
    vi.mocked(useNavigate).mockReturnValue((options) => {
      if (typeof options.search === "function") {
        search = options.search(search);
      } else if (options.search && options.search !== true) {
        search = options.search;
      }
      return Promise.resolve();
    });
    const component = Route.options.component;
    if (!component) throw new Error("Company search route has no component");

    renderToStaticMarkup(createElement(component));
    vi.mocked(CompanySearchTab).mock.calls[0][0].onOpenIndicators(
      "123456789012",
    );
    expect(search).toEqual({
      ...filters,
      bin: "123456789012",
      tab: "indicators",
    });

    renderToStaticMarkup(createElement(component));
    vi.mocked(Tabs).mock.lastCall?.[0].onValueChange?.("search");
    expect(search).toEqual({ ...filters, bin: "123456789012", tab: "search" });

    vi.mocked(Tabs).mock.lastCall?.[0].onValueChange?.("indicators");
    expect(search).toEqual({
      ...filters,
      bin: "123456789012",
      tab: "indicators",
    });
  });
});
