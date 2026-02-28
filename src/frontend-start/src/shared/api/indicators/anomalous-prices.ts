import { createClient } from "@connectrpc/connect";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { toast } from "sonner";
import { AnomalousPricesService } from "@/gen/anomalous_prices/v1/anomalous_prices_pb";
import { transport } from "../transport";

const client = createClient(AnomalousPricesService, transport);
const QK = "anomalous-prices";

export function useAnomalousPrices(req: {
  pagination: { page: number; limit: number };
  searchText?: any;
  year: number;
  status?: number;
  truCode?: string;
  deviationType?: number;
  sortCriteria?: any[];
}) {
  return useQuery({
    queryKey: [QK, req],
    queryFn: () => client.getAnomalousPrices(req),
    placeholderData: (prev) => prev,
  });
}

export function useAnomalousPricesYears() {
  return useQuery({
    queryKey: [QK, "years"],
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
      qc.invalidateQueries({ queryKey: [QK] });
      toast.success("Статус обновлён");
    },
    onError: (e: any) => toast.error(e?.message ?? "Ошибка"),
  });
}
