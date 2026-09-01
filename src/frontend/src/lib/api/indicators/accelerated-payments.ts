import { AcceleratedPaymentsService } from "@proto/indicators/v1/accelerated_payments_pb";
import { useQuery } from "@tanstack/react-query";
import { createServerFn, useServerFn } from "@tanstack/react-start";
import type {
  CommonFiltersInput,
  PaginationInput,
  SortCriteriaInput,
} from "../proto";
import { privateKey } from "../query-keys";
import { createGoClient } from "../transport";
import { indicatorListFiltersSchema } from "../validation";

const QK = "accelerated-payments";

export type AcceleratedPaymentsFilters = {
  pagination: PaginationInput;
  commonFilters?: CommonFiltersInput;
  sort?: SortCriteriaInput;
};

export const getAcceleratedPaymentsFn = createServerFn({ method: "POST" })
  .validator(indicatorListFiltersSchema)
  .handler(async ({ data }) => {
    const client = createGoClient(AcceleratedPaymentsService);
    return client.getAcceleratedPayments(data);
  });

export function useAcceleratedPayments(req: AcceleratedPaymentsFilters | null) {
  const getAcceleratedPayments = useServerFn(getAcceleratedPaymentsFn);
  return useQuery({
    queryKey: privateKey(QK, req),
    queryFn: () => getAcceleratedPayments({ data: req! }),
    enabled: !!req,
    placeholderData: (prev) => prev,
  });
}

export const getAcceleratedPaymentsFilterOptionsFn = createServerFn({
  method: "GET",
}).handler(async () => {
  const client = createGoClient(AcceleratedPaymentsService);
  return client.getFilterOptions({});
});

export function useAcceleratedPaymentsFilterOptions() {
  const getFilterOptions = useServerFn(getAcceleratedPaymentsFilterOptionsFn);
  return useQuery({
    queryKey: privateKey(QK, "filter-options"),
    queryFn: () => getFilterOptions(),
    staleTime: Infinity,
  });
}
