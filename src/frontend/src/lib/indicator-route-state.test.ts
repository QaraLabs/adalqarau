import { describe, expect, it } from "vitest";
import {
  buildIndicatorSearchOptions,
  updateIndicatorSearch,
} from "./indicator-route-state";

describe("indicator route state", () => {
  it("maps only the active search variant", () => {
    expect(buildIndicatorSearchOptions("123", "supplier")).toEqual({
      id: "",
      customer: "",
      supplier: "123",
    });
    expect(buildIndicatorSearchOptions("", "customer")).toBeUndefined();
  });

  it("resets the page for filter changes and preserves it for pagination", () => {
    const previous = { page: 4, year: 2025, sort: "ID::DESC" };

    expect(updateIndicatorSearch(previous, { year: 2024 })).toEqual({
      page: undefined,
      year: 2024,
      sort: "ID::DESC",
    });
    expect(updateIndicatorSearch(previous, { page: 5 }, false)).toEqual({
      page: 5,
      year: 2025,
      sort: "ID::DESC",
    });
  });

  it("drops sorting by dimensions hidden by active filters", () => {
    expect(
      updateIndicatorSearch({ sort: "YEAR::ASC" }, { year: 2025 }),
    ).toMatchObject({ year: 2025, sort: undefined });
    expect(
      updateIndicatorSearch({ sort: "REGION::DESC" }, { region: 3 }),
    ).toMatchObject({ region: 3, sort: undefined });
  });

  it("keeps sorting by a visible dimension", () => {
    expect(
      updateIndicatorSearch({ sort: "REGION::ASC" }, { year: 2025 }),
    ).toMatchObject({ year: 2025, sort: "REGION::ASC" });
    expect(
      updateIndicatorSearch({ sort: "YEAR::DESC" }, { region: 3 }),
    ).toMatchObject({ region: 3, sort: "YEAR::DESC" });
  });
});
