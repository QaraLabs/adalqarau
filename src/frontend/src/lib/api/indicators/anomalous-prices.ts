import {
  AnomalousPricesService,
  DeviationType,
} from "@proto/anomalous_prices/v1/anomalous_prices_pb";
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

const QK = "anomalous-prices";

export { DeviationType };
export type AnomalousPricesFilters = {
  pagination: PaginationInput;
  searchText?: SortOptionsInput;
  year: number;
  status?: number;
  truCode?: string;
  deviationType?: number;
  extremeDeviationThreshold?: number;
  sortCriteria?: SortCriteriaInput[];
};

export const getAnomalousPricesFn = createServerFn({ method: "POST" })
  .inputValidator((data: AnomalousPricesFilters) => data)
  .handler(async ({ data }) => {
    const client = createGoClient(AnomalousPricesService);
    return client.getAnomalousPrices(data);
  });

export function useAnomalousPrices(req: AnomalousPricesFilters | null) {
  const getAnomalousPrices = useServerFn(getAnomalousPricesFn);
  return useQuery({
    queryKey: privateKey(QK, req),
    queryFn: () => getAnomalousPrices({ data: req! }),
    enabled: !!req,
    placeholderData: (prev) => prev,
  });
}

export const getAnomalousPriceComparisonFn = createServerFn({ method: "POST" })
  .inputValidator((data: { id: bigint }) => data)
  .handler(async ({ data }) => {
    const client = createGoClient(AnomalousPricesService);
    return client.getAnomalousPriceComparison(data);
  });

export function useAnomalousPriceComparison(
  id: bigint | null,
  enabled: boolean,
) {
  const getAnomalousPriceComparison = useServerFn(
    getAnomalousPriceComparisonFn,
  );
  return useQuery({
    queryKey: privateKey(QK, "comparison", id?.toString()),
    queryFn: () => getAnomalousPriceComparison({ data: { id: id! } }),
    enabled: enabled && id != null,
  });
}

export const getAnomalousPricesYearsFn = createServerFn({
  method: "GET",
}).handler(async () => {
  const client = createGoClient(AnomalousPricesService);
  return client.getAnomalousPricesYears({});
});

export function useAnomalousPricesYears() {
  const getAnomalousPricesYears = useServerFn(getAnomalousPricesYearsFn);
  return useQuery({
    queryKey: privateKey(QK, "years"),
    queryFn: () => getAnomalousPricesYears(),
    staleTime: Infinity,
  });
}

export const updateAnomalousPriceFn = createServerFn({ method: "POST" })
  .inputValidator(
    (data: { id: bigint; status: number; reason?: string }) => data,
  )
  .handler(async ({ data }) => {
    const client = createGoClient(AnomalousPricesService);
    return client.updateAnomalousPrice(data);
  });

export function useUpdateAnomalousPrice() {
  const qc = useQueryClient();
  const updateAnomalousPrice = useServerFn(updateAnomalousPriceFn);
  return useMutation({
    mutationFn: (vars: { id: bigint; status: number; reason?: string }) =>
      updateAnomalousPrice({ data: vars }),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: privateKey(QK) });
      toast.success(m.toast_status_updated());
    },
    onError: (error) => toast.error(getErrorMessage(error)),
  });
}
