import { MinimalDumpingService } from "@proto/minimal_dumping/v1/minimal_dumping_pb";
import { useQuery } from "@tanstack/react-query";
import { createServerFn, useServerFn } from "@tanstack/react-start";
import type {
  CommonFiltersInput,
  PaginationInput,
  SortCriteriaInput,
} from "../proto";
import { privateKey } from "../query-keys";
import { createGoClient } from "../transport";

const QK = "minimal-dumping";

export type MinimalDumpingFilters = {
  pagination: PaginationInput;
  commonFilters?: CommonFiltersInput;
  sort?: SortCriteriaInput;
};

export const getMinimalDumpingContractsFn = createServerFn({ method: "POST" })
  .inputValidator((data: MinimalDumpingFilters) => data)
  .handler(async ({ data }) => {
    const client = createGoClient(MinimalDumpingService);
    return client.getMinimalDumpingContracts(data);
  });

export function useMinimalDumpingContracts(req: MinimalDumpingFilters | null) {
  const getMinimalDumpingContracts = useServerFn(getMinimalDumpingContractsFn);
  return useQuery({
    queryKey: privateKey(QK, req),
    queryFn: () => getMinimalDumpingContracts({ data: req! }),
    enabled: !!req,
    placeholderData: (prev) => prev,
  });
}

export const getMinimalDumpingFilterOptionsFn = createServerFn({
  method: "GET",
}).handler(async () => {
  const client = createGoClient(MinimalDumpingService);
  return client.getFilterOptions({});
});

export function useMinimalDumpingFilterOptions() {
  const getFilterOptions = useServerFn(getMinimalDumpingFilterOptionsFn);
  return useQuery({
    queryKey: privateKey(QK, "filter-options"),
    queryFn: () => getFilterOptions(),
    staleTime: Infinity,
  });
}
