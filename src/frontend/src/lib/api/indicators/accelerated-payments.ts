import { AcceleratedPaymentsService } from "@proto/accelerated_payments/v1/accelerated_payments_pb";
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

const QK = "accelerated-payments";

export type AcceleratedPaymentsFilters = {
  pagination: PaginationInput;
  searchText?: SortOptionsInput;
  year: number;
  status?: number;
  sortCriteria?: SortCriteriaInput[];
};

export const getAcceleratedPaymentsFn = createServerFn({ method: "POST" })
  .inputValidator((data: AcceleratedPaymentsFilters) => data)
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

export const getAcceleratedPaymentsYearsFn = createServerFn({
  method: "GET",
}).handler(async () => {
  const client = createGoClient(AcceleratedPaymentsService);
  return client.getAcceleratedPaymentsYears({});
});

export function useAcceleratedPaymentsYears() {
  const getAcceleratedPaymentsYears = useServerFn(
    getAcceleratedPaymentsYearsFn,
  );
  return useQuery({
    queryKey: privateKey(QK, "years"),
    queryFn: () => getAcceleratedPaymentsYears(),
    staleTime: Infinity,
  });
}

export const updateAcceleratedPaymentFn = createServerFn({ method: "POST" })
  .inputValidator(
    (data: { id: bigint; status: number; reason?: string }) => data,
  )
  .handler(async ({ data }) => {
    const client = createGoClient(AcceleratedPaymentsService);
    return client.updateAcceleratedPayment(data);
  });

export function useUpdateAcceleratedPayment() {
  const qc = useQueryClient();
  const updateAcceleratedPayment = useServerFn(updateAcceleratedPaymentFn);
  return useMutation({
    mutationFn: (vars: { id: bigint; status: number; reason?: string }) =>
      updateAcceleratedPayment({ data: vars }),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: privateKey(QK) });
      toast.success(m.toast_status_updated());
    },
    onError: (error) => toast.error(getErrorMessage(error)),
  });
}
