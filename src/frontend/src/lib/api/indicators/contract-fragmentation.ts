import { ContractFragmentationService } from "@proto/contract_fragmentation/v1/contract_fragmentation_pb";
import { useQuery } from "@tanstack/react-query";
import { createServerFn, useServerFn } from "@tanstack/react-start";
import type {
  CommonFiltersInput,
  PaginationInput,
  SortCriteriaInput,
} from "../proto";
import { privateKey } from "../query-keys";
import { createGoClient } from "../transport";

const QK = "contract-fragmentation";

export type ContractFragmentationFilters = {
  pagination: PaginationInput;
  commonFilters?: CommonFiltersInput;
  truCode?: string;
  sort?: SortCriteriaInput;
};

export const getContractFragmentationsFn = createServerFn({ method: "POST" })
  .inputValidator((data: ContractFragmentationFilters) => data)
  .handler(async ({ data }) => {
    const client = createGoClient(ContractFragmentationService);
    return client.getContractFragmentations(data);
  });

export function useContractFragmentations(
  req: ContractFragmentationFilters | null,
) {
  const getContractFragmentations = useServerFn(getContractFragmentationsFn);
  return useQuery({
    queryKey: privateKey(QK, req),
    queryFn: () => getContractFragmentations({ data: req! }),
    enabled: !!req,
    placeholderData: (prev) => prev,
  });
}

export const getContractFragmentationFilterOptionsFn = createServerFn({
  method: "GET",
}).handler(async () => {
  const client = createGoClient(ContractFragmentationService);
  return client.getFilterOptions({});
});

export function useContractFragmentationFilterOptions() {
  const getFilterOptions = useServerFn(getContractFragmentationFilterOptionsFn);
  return useQuery({
    queryKey: privateKey(QK, "filter-options"),
    queryFn: () => getFilterOptions(),
    staleTime: Infinity,
  });
}
