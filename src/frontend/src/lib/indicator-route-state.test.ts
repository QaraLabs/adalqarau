import { describe, expect, it } from "vitest";
import { IndicatorStatus } from "@/lib/api/proto";
import {
  buildIndicatorSearchOptions,
  getIndicatorRouteStatus,
  updateIndicatorSearch,
} from "./indicator-route-state";

describe("indicator route state", () => {
  it("maps the active search variant without populating other fields", () => {
    expect(buildIndicatorSearchOptions("123", "supplier")).toEqual({
      id: "",
      customer: "",
      supplier: "123",
    });
    expect(buildIndicatorSearchOptions("", "customer")).toBeUndefined();
  });

  it("resets page by default and preserves it for pagination", () => {
    const previous = { page: 4, year: 2025, sort: "ID:DESC" };

    expect(updateIndicatorSearch(previous, { year: 2024 })).toEqual({
      page: undefined,
      year: 2024,
      sort: "ID:DESC",
    });
    expect(updateIndicatorSearch(previous, { page: 5 }, false)).toEqual({
      page: 5,
      year: 2025,
      sort: "ID:DESC",
    });
  });

  it("forces viewer routes to in-review status", () => {
    expect(getIndicatorRouteStatus(3, true)).toBe(IndicatorStatus.IN_REVIEW);
    expect(getIndicatorRouteStatus(3, false)).toBe(3);
  });
});
