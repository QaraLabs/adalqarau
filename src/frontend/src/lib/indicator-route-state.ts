import { IndicatorStatus } from "@/lib/api/proto";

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

export function getIndicatorRouteStatus(
  status: number | undefined,
  isViewer: boolean,
) {
  return isViewer ? IndicatorStatus.IN_REVIEW : status;
}

export function updateIndicatorSearch<TSearch extends { page?: number }>(
  previous: TSearch,
  updates: Partial<TSearch>,
  resetPage = true,
): TSearch {
  return {
    ...previous,
    ...updates,
    ...(resetPage ? { page: undefined } : {}),
  };
}
