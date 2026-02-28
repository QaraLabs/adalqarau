import { createClient } from "@connectrpc/connect";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { toast } from "sonner";
import { MinimalDumpingService } from "@/gen/minimal_dumping/v1/minimal_dumping_pb";
import { transport } from "../transport";

const client = createClient(MinimalDumpingService, transport);
const QK = "minimal-dumping";

export function useMinimalDumpingContracts(req: {
  pagination: { page: number; limit: number };
  searchText?: any;
  year: number;
  status?: number;
  sortCriteria?: any[];
  faktTradeMethod?: string;
}) {
  return useQuery({
    queryKey: [QK, req],
    queryFn: () => client.getMinimalDumpingContracts(req),
    placeholderData: (prev) => prev,
  });
}

export function useMinimalDumpingFaktTradeMethods() {
  return useQuery({
    queryKey: [QK, "fakt-trade-methods"],
    queryFn: () => client.getMinimalDumpingFaktTradeMethods({}),
    staleTime: Infinity,
  });
}

export function useMinimalDumpingYears() {
  return useQuery({
    queryKey: [QK, "years"],
    queryFn: () => client.getMinimalDumpingYears({}),
    staleTime: Infinity,
  });
}

export function useUpdateMinimalDumping() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (vars: { id: bigint; status: number; reason?: string }) =>
      client.updateMinimalDumping({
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
