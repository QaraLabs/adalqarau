import { PartnershipIntensityService } from "@proto/partnership_intensity/v1/partnership_intensity_pb";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { createServerFn, useServerFn } from "@tanstack/react-start";
import { toast } from "sonner";
import { m } from "@/paraglide/messages.js";
import type {
  PaginationInput,
  SortCriteriaInput,
  SortOptionsInput,
} from "../proto";
import { getErrorMessage } from "../errors";
import { privateKey } from "../query-keys";
import { createGoClient } from "../transport";

const QK = "partnership-intensity";

export type PartnershipIntensityFilters = {
  pagination: PaginationInput;
  searchText?: SortOptionsInput;
  year: number;
  status?: number;
  sortCriteria?: SortCriteriaInput[];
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

export const updatePartnershipIntensityFn = createServerFn({ method: "POST" })
  .inputValidator(
    (data: { id: bigint; status: number; reason?: string }) => data,
  )
  .handler(async ({ data }) => {
    const client = createGoClient(PartnershipIntensityService);
    return client.updatePartnershipIntensity(data);
  });

export function useUpdatePartnershipIntensity() {
  const qc = useQueryClient();
  const updatePartnershipIntensity = useServerFn(updatePartnershipIntensityFn);
  return useMutation({
    mutationFn: (vars: { id: bigint; status: number; reason?: string }) =>
      updatePartnershipIntensity({ data: vars }),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: privateKey(QK) });
      toast.success(m.toast_status_updated());
    },
    onError: (error) => toast.error(getErrorMessage(error)),
  });
}
