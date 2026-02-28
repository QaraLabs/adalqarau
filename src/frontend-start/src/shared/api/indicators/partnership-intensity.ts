import { createClient } from "@connectrpc/connect";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { toast } from "sonner";
import { PartnershipIntensityService } from "@/gen/partnership_intensity/v1/partnership_intensity_pb";
import { transport } from "../transport";

const client = createClient(PartnershipIntensityService, transport);
const QK = "partnership-intensity";

export function usePartnershipIntensities(req: {
  pagination: { page: number; limit: number };
  searchText?: any;
  year: number;
  status?: number;
  sortCriteria?: any[];
}) {
  return useQuery({
    queryKey: [QK, req],
    queryFn: () => client.getPartnershipIntensities(req),
    placeholderData: (prev) => prev,
  });
}

export function useUpdatePartnershipIntensity() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (vars: { id: bigint; status: number; reason?: string }) =>
      client.updatePartnershipIntensity({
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
