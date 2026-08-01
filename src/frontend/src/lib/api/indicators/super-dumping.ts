import { SuperDumpingService } from "@proto/super_dumping/v1/super_dumping_pb";
import { useQuery } from "@tanstack/react-query";
import { createServerFn, useServerFn } from "@tanstack/react-start";
import type {
  CommonFiltersInput,
  PaginationInput,
  SortCriteriaInput,
} from "../proto";
import { privateKey } from "../query-keys";
import { createGoClient } from "../transport";

const QK = "super-dumping";

export type SuperDumpingFilters = {
  pagination: PaginationInput;
  commonFilters?: CommonFiltersInput;
  sort?: SortCriteriaInput;
};

export const getSuperDumpingContractsFn = createServerFn({ method: "POST" })
  .inputValidator((data: SuperDumpingFilters) => data)
  .handler(async ({ data }) => {
    const client = createGoClient(SuperDumpingService);
    return client.getSuperDumpingContracts(data);
  });

export function useSuperDumpingContracts(req: SuperDumpingFilters | null) {
  const getSuperDumpingContracts = useServerFn(getSuperDumpingContractsFn);
  return useQuery({
    queryKey: privateKey(QK, req),
    queryFn: () => getSuperDumpingContracts({ data: req! }),
    enabled: !!req,
    placeholderData: (prev) => prev,
  });
}

export const getSuperDumpingFilterOptionsFn = createServerFn({
  method: "GET",
}).handler(async () => {
  const client = createGoClient(SuperDumpingService);
  return client.getFilterOptions({});
});

export function useSuperDumpingFilterOptions() {
  const getFilterOptions = useServerFn(getSuperDumpingFilterOptionsFn);
  return useQuery({
    queryKey: privateKey(QK, "filter-options"),
    queryFn: () => getFilterOptions(),
    staleTime: Infinity,
  });
}
