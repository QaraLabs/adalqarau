import { createClient } from "@connectrpc/connect";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { toast } from "sonner";
import { PartnershipIntensityService } from "@/gen/partnership_intensity/v1/partnership_intensity_pb";
import { m } from "@/paraglide/messages.js";
import type {
  PaginationInput,
  SortCriteriaInput,
  SortOptionsInput,
} from "../proto";
import { getErrorMessage } from "../errors";
import { privateKey } from "../query-keys";
import { transport } from "../transport";

const client = createClient(PartnershipIntensityService, transport);
const QK = "partnership-intensity";

export type PartnershipIntensityFilters = {
  pagination: PaginationInput;
  searchText?: SortOptionsInput;
  year: number;
  status?: number;
  sortCriteria?: SortCriteriaInput[];
};

export function usePartnershipIntensities(req: PartnershipIntensityFilters) {
  return useQuery({
    queryKey: privateKey(QK, req),
    queryFn: () => client.getPartnershipIntensities(req),
    placeholderData: (prev) => prev,
  });
}

export function usePartnershipContracts(
  req: {
    customerBin: string;
    supplierBin: string;
    year: number;
    pagination: PaginationInput;
  },
  enabled: boolean,
) {
  return useQuery({
    queryKey: privateKey(QK, "contracts", req),
    queryFn: () => client.getPartnershipContracts(req),
    enabled,
    placeholderData: (prev) => prev,
  });
}

export function useUpdatePartnershipIntensity() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (vars: { id: bigint; status: number; reason?: string }) =>
      client.updatePartnershipIntensity({
        id: vars.id,
        status: vars.status,
        reason: vars.reason,
      }),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: privateKey(QK) });
      toast.success(m.toast_status_updated());
    },
    onError: (error) => toast.error(getErrorMessage(error)),
  });
}
