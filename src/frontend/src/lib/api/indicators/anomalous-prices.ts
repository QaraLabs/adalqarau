import {
  AnomalousPricesService,
  DeviationType,
} from "@proto/indicators/v1/anomalous_prices_pb";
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
  boundedTextSchema,
  commonFiltersSchema,
  paginationSchema,
  positiveBigIntSchema,
  sortCriteriaSchema,
} from "../validation";

const QK = "anomalous-prices";

export { DeviationType };
export type AnomalousPricesFilters = {
  pagination: PaginationInput;
  commonFilters?: CommonFiltersInput;
  truCode?: string;
  deviationType?: number;
  minDeviation?: number;
  maxDeviation?: number;
  sort?: SortCriteriaInput;
};

export const getAnomalousPricesFn = createServerFn({ method: "POST" })
  .validator(
    z.object({
      pagination: paginationSchema,
      commonFilters: commonFiltersSchema.optional(),
      truCode: boundedTextSchema.optional(),
      deviationType: z.number().int().nonnegative().optional(),
      minDeviation: z.number().finite().optional(),
      maxDeviation: z.number().finite().optional(),
      sort: sortCriteriaSchema.optional(),
    }),
  )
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
  .validator(z.object({ id: positiveBigIntSchema }))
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

export const getAnomalousPricesFilterOptionsFn = createServerFn({
  method: "GET",
}).handler(async () => {
  const client = createGoClient(AnomalousPricesService);
  return client.getFilterOptions({});
});

export function useAnomalousPricesFilterOptions() {
  const getFilterOptions = useServerFn(getAnomalousPricesFilterOptionsFn);
  return useQuery({
    queryKey: privateKey(QK, "filter-options"),
    queryFn: () => getFilterOptions(),
    staleTime: Infinity,
  });
}
