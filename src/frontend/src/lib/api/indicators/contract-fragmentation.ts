import { ContractFragmentationService } from "@proto/contract_fragmentation/v1/contract_fragmentation_pb";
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

const QK = "contract-fragmentation";

export type ContractFragmentationFilters = {
  pagination: PaginationInput;
  searchText?: SortOptionsInput;
  year: number;
  status?: number;
  faktTradeMethod?: string;
  truCode?: string;
  sortCriteria?: SortCriteriaInput[];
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

export const getContractFragmentationYearsFn = createServerFn({
  method: "GET",
}).handler(async () => {
  const client = createGoClient(ContractFragmentationService);
  return client.getContractFragmentationYears({});
});

export function useContractFragmentationYears() {
  const getContractFragmentationYears = useServerFn(
    getContractFragmentationYearsFn,
  );
  return useQuery({
    queryKey: privateKey(QK, "years"),
    queryFn: () => getContractFragmentationYears(),
    staleTime: Infinity,
  });
}

export const getContractFragmentationFaktTradeMethodsFn = createServerFn({
  method: "GET",
}).handler(async () => {
  const client = createGoClient(ContractFragmentationService);
  return client.getContractFragmentationFaktTradeMethods({});
});

export function useContractFragmentationFaktTradeMethods(enabled = true) {
  const getContractFragmentationFaktTradeMethods = useServerFn(
    getContractFragmentationFaktTradeMethodsFn,
  );
  return useQuery({
    queryKey: privateKey(QK, "fakt-trade-methods"),
    queryFn: () => getContractFragmentationFaktTradeMethods(),
    enabled,
    staleTime: Infinity,
  });
}

export const updateContractFragmentationFn = createServerFn({ method: "POST" })
  .inputValidator(
    (data: { id: bigint; status: number; reason?: string }) => data,
  )
  .handler(async ({ data }) => {
    const client = createGoClient(ContractFragmentationService);
    return client.updateContractFragmentation(data);
  });

export function useUpdateContractFragmentation() {
  const qc = useQueryClient();
  const updateContractFragmentation = useServerFn(
    updateContractFragmentationFn,
  );
  return useMutation({
    mutationFn: (vars: { id: bigint; status: number; reason?: string }) =>
      updateContractFragmentation({ data: vars }),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: privateKey(QK) });
      toast.success(m.toast_status_updated());
    },
    onError: (error) => toast.error(getErrorMessage(error)),
  });
}
