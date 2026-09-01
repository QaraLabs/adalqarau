import { PartnershipIntensityService } from "@proto/indicators/v1/partnership_intensity_pb";
import { useQuery } from "@tanstack/react-query";
import { createServerFn, useServerFn } from "@tanstack/react-start";
import { z } from "zod";
import type {
  CommonFiltersInput,
  PaginationInput,
  SortCriteriaInput,
} from "../proto";
import { privateKey } from "../query-keys";
import { createGoClient } from "../transport";
import {
  binSchema,
  indicatorListFiltersSchema,
  paginationSchema,
  yearSchema,
} from "../validation";

const QK = "partnership-intensity";

export type PartnershipIntensityFilters = {
  pagination: PaginationInput;
  commonFilters?: CommonFiltersInput;
  sort?: SortCriteriaInput;
};

export const getPartnershipIntensitiesFn = createServerFn({ method: "POST" })
  .validator(indicatorListFiltersSchema)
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
  .validator(
    z.object({
      customerBin: binSchema,
      supplierBin: binSchema,
      year: yearSchema,
      pagination: paginationSchema,
    }),
  )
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
