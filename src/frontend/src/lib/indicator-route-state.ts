export type IndicatorSearchVariant = "id" | "customer" | "supplier";

export type IndicatorSearchText = {
  id: string;
  customer: string;
  supplier: string;
};

export function buildIndicatorSearchOptions(
  searchText: string,
  searchVariant: IndicatorSearchVariant,
): IndicatorSearchText | undefined {
  if (!searchText) return undefined;

  return {
    id: searchVariant === "id" ? searchText : "",
    customer: searchVariant === "customer" ? searchText : "",
    supplier: searchVariant === "supplier" ? searchText : "",
  };
}

type IndicatorSearchState = Record<string, unknown> & {
  page?: number;
  year?: number | "all";
  region?: number;
  sort?: string;
};

export function updateIndicatorSearch<TSearch extends IndicatorSearchState>(
  previous: TSearch,
  updates: Partial<IndicatorSearchState>,
  resetPage = true,
): TSearch {
  const next = {
    ...previous,
    ...updates,
    ...(resetPage ? { page: undefined } : {}),
  };

  const [sortField] = next.sort?.split("::") ?? [];
  // The year column is on screen while the list covers all years.
  if (typeof next.year === "number" && sortField === "YEAR") {
    next.sort = undefined;
  }
  if (next.region && sortField === "REGION") {
    next.sort = undefined;
  }

  return next;
}

/** Search params that say what is shown and how, not which rows match. */
const viewParams = new Set(["indicator", "searchVariant", "sort"]);

/** Drops every filter of an indicator list, so one navigation clears them. */
export function clearIndicatorFilters<TSearch extends IndicatorSearchState>(
  previous: TSearch,
): TSearch {
  const filters = Object.keys(previous).filter((key) => !viewParams.has(key));
  return updateIndicatorSearch(previous, {
    ...Object.fromEntries(filters.map((key) => [key, undefined])),
    year: "all",
  });
}
