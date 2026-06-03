import { createClient } from "@connectrpc/connect";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { toast } from "sonner";
import {
  AnomalousPricesService,
  DeviationType,
} from "@/gen/anomalous_prices/v1/anomalous_prices_pb";
import { m } from "@/paraglide/messages.js";
import type {
  PaginationInput,
  SortCriteriaInput,
  SortOptionsInput,
} from "../proto";
import { getErrorMessage } from "../errors";
import { privateKey } from "../query-keys";
import { transport } from "../transport";

const client = createClient(AnomalousPricesService, transport);
const QK = "anomalous-prices";

export { DeviationType };
export type AnomalousPricesFilters = {
  pagination: PaginationInput;
  searchText?: SortOptionsInput;
  year: number;
  status?: number;
  truCode?: string;
  deviationType?: number;
  sortCriteria?: SortCriteriaInput[];
};

export function useAnomalousPrices(req: AnomalousPricesFilters) {
  return useQuery({
    queryKey: privateKey(QK, req),
    queryFn: () => client.getAnomalousPrices(req),
    placeholderData: (prev) => prev,
  });
}

export function useAnomalousPricesYears() {
  return useQuery({
    queryKey: privateKey(QK, "years"),
    queryFn: () => client.getAnomalousPricesYears({}),
    staleTime: Infinity,
  });
}

export function useUpdateAnomalousPrice() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (vars: { id: bigint; status: number; reason?: string }) =>
      client.updateAnomalousPrice({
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
