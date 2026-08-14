import { describe, expect, it } from "vitest";
import {
  buildIndicatorSearchOptions,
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

  it("drops hidden-year sorting when year is selected", () => {
    expect(
      updateIndicatorSearch({ sort: "YEAR::ASC" }, { year: 2025 }),
    ).toEqual({
      page: undefined,
      year: 2025,
      sort: undefined,
    });
  });

  it("drops hidden-region sorting when region is selected", () => {
    expect(
      updateIndicatorSearch({ region: 3, sort: "REGION::ASC" }, { region: 3 }),
    ).toEqual({
      page: undefined,
      region: 3,
      sort: undefined,
    });
  });

  it("keeps sorting for the remaining visible dimension", () => {
    expect(
      updateIndicatorSearch({ sort: "REGION::ASC" }, { year: 2025 }),
    ).toMatchObject({ year: 2025, sort: "REGION::ASC" });
    expect(
      updateIndicatorSearch({ sort: "YEAR::DESC" }, { region: 3 }),
    ).toMatchObject({ region: 3, sort: "YEAR::DESC" });
  });

  it("keeps non-hidden sorting when both dimensions are filtered", () => {
    const previous: {
      year?: number;
      region?: number;
      sort?: string;
    } = { year: 2025, region: 3, sort: "ID::DESC" };

    expect(updateIndicatorSearch(previous, { region: 3 })).toEqual({
      page: undefined,
      year: 2025,
      region: 3,
      sort: "ID::DESC",
    });
  });
});
