import { createClient } from "@connectrpc/connect";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { toast } from "sonner";
import { AcceleratedPaymentsService } from "@/gen/accelerated_payments/v1/accelerated_payments_pb";
import { transport } from "../transport";

const client = createClient(AcceleratedPaymentsService, transport);
const QK = "accelerated-payments";

export function useAcceleratedPayments(req: {
  pagination: { page: number; limit: number };
  searchText?: any;
  year: number;
  status?: number;
  sortCriteria?: any[];
}) {
  return useQuery({
    queryKey: [QK, req],
    queryFn: () => client.getAcceleratedPayments(req),
    placeholderData: (prev) => prev,
  });
}

export function useAcceleratedPaymentsYears() {
  return useQuery({
    queryKey: [QK, "years"],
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
      qc.invalidateQueries({ queryKey: [QK] });
      toast.success("Статус обновлён");
    },
    onError: (e: any) => toast.error(e?.message ?? "Ошибка"),
  });
}
