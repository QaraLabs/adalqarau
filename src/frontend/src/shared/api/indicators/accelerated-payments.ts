import { createClient } from "@connectrpc/connect";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { toast } from "sonner";
import { AcceleratedPaymentsService } from "@/gen/accelerated_payments/v1/accelerated_payments_pb";
import { m } from "@/paraglide/messages.js";
import type {
  PaginationInput,
  SortCriteriaInput,
  SortOptionsInput,
} from "../proto";
import { getErrorMessage } from "../errors";
import { privateKey } from "../query-keys";
import { transport } from "../transport";

const client = createClient(AcceleratedPaymentsService, transport);
const QK = "accelerated-payments";

export type AcceleratedPaymentsFilters = {
  pagination: PaginationInput;
  searchText?: SortOptionsInput;
  year: number;
  status?: number;
  sortCriteria?: SortCriteriaInput[];
};

export function useAcceleratedPayments(req: AcceleratedPaymentsFilters) {
  return useQuery({
    queryKey: privateKey(QK, req),
    queryFn: () => client.getAcceleratedPayments(req),
    placeholderData: (prev) => prev,
  });
}

export function useAcceleratedPaymentsYears() {
  return useQuery({
    queryKey: privateKey(QK, "years"),
    queryFn: () => client.getAcceleratedPaymentsYears({}),
    staleTime: Infinity,
  });
}

export function useUpdateAcceleratedPayment() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (vars: { id: bigint; status: number; reason?: string }) =>
      client.updateAcceleratedPayment({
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
