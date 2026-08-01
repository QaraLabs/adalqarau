import { PartnershipIntensityService } from "@proto/partnership_intensity/v1/partnership_intensity_pb";
import { useQuery } from "@tanstack/react-query";
import { createServerFn, useServerFn } from "@tanstack/react-start";
import type {
  CommonFiltersInput,
  PaginationInput,
  SortCriteriaInput,
} from "../proto";
import { privateKey } from "../query-keys";
import { createGoClient } from "../transport";

const QK = "partnership-intensity";

export type PartnershipIntensityFilters = {
  pagination: PaginationInput;
  commonFilters?: CommonFiltersInput;
  sort?: SortCriteriaInput;
};

export const getPartnershipIntensitiesFn = createServerFn({ method: "POST" })
  .inputValidator((data: PartnershipIntensityFilters) => data)
  .handler(async ({ data }) => {
    const client = createGoClient(PartnershipIntensityService);
    return client.getPartnershipIntensities(data);
  });

export function usePartnershipIntensities(
  req: PartnershipIntensityFilters | null,
) {
  const getPartnershipIntensities = useServerFn(getPartnershipIntensitiesFn);
  return useQuery({
    queryKey: privateKey(QK, req),
    queryFn: () => getPartnershipIntensities({ data: req! }),
    enabled: !!req,
    placeholderData: (prev) => prev,
  });
}

export const getPartnershipIntensityFilterOptionsFn = createServerFn({
  method: "GET",
}).handler(async () => {
  const client = createGoClient(PartnershipIntensityService);
  return client.getFilterOptions({});
});

export function usePartnershipIntensityFilterOptions() {
  const getFilterOptions = useServerFn(getPartnershipIntensityFilterOptionsFn);
  return useQuery({
    queryKey: privateKey(QK, "filter-options"),
    queryFn: () => getFilterOptions(),
    staleTime: Infinity,
  });
}

type PartnershipContractsInput = {
  customerBin: string;
  supplierBin: string;
  year: number;
  pagination: PaginationInput;
};

export const getPartnershipContractsFn = createServerFn({ method: "POST" })
  .inputValidator((data: PartnershipContractsInput) => data)
  .handler(async ({ data }) => {
    const client = createGoClient(PartnershipIntensityService);
    return client.getPartnershipContracts(data);
  });

export function usePartnershipContracts(
  req: PartnershipContractsInput,
  enabled: boolean,
) {
  const getPartnershipContracts = useServerFn(getPartnershipContractsFn);
  return useQuery({
    queryKey: privateKey(QK, "contracts", req),
    queryFn: () => getPartnershipContracts({ data: req }),
    enabled,
    placeholderData: (prev) => prev,
  });
}
