import { useQuery } from "@tanstack/react-query";
import type {
  CommonFiltersInput,
  PaginationInput,
  SortCriteriaInput,
} from "../proto";
import { privateKey } from "../query-keys";

export type DumpingFilters = {
  pagination: PaginationInput;
  commonFilters?: CommonFiltersInput;
  sort?: SortCriteriaInput;
};

export function useDumpingContractsQuery<T>(
  queryKey: string,
  request: DumpingFilters | null,
  query: (request: DumpingFilters) => Promise<T>,
) {
  return useQuery({
    queryKey: privateKey(queryKey, request),
    queryFn: () => query(request!),
    enabled: request != null,
    placeholderData: (previous) => previous,
  });
}

export function useDumpingFilterOptionsQuery<T>(
  queryKey: string,
  query: () => Promise<T>,
) {
  return useQuery({
    queryKey: privateKey(queryKey, "filter-options"),
    queryFn: query,
    staleTime: Infinity,
  });
}
