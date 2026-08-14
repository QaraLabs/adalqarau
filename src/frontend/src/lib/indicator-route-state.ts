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
  year?: number;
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
  if (next.year && sortField === "YEAR") {
    next.sort = undefined;
  }
  if (next.region && sortField === "REGION") {
    next.sort = undefined;
  }

  return next;
}
