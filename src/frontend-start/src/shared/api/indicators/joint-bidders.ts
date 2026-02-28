import { createClient } from "@connectrpc/connect";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { toast } from "sonner";
import { JointBiddersService } from "@/gen/joint_bidders/v1/joint_bidders_pb";
import { transport } from "../transport";

const client = createClient(JointBiddersService, transport);
const QK = "joint-bidders";

export function useJointBidders(req: {
  pagination: { page: number; limit: number };
  searchText?: any;
  year: number;
  status?: number;
  filterBins?: string[];
  participantCount?: number;
  sortCriteria?: any[];
}) {
  return useQuery({
    queryKey: [QK, req],
    queryFn: () => client.getJointBidders(req),
    placeholderData: (prev) => prev,
  });
}

export function useJointBiddersYears() {
  return useQuery({
    queryKey: [QK, "years"],
    queryFn: () => client.getAvailableYears({}),
    staleTime: Infinity,
  });
}

export function useUpdateJointBidder() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (vars: { id: bigint; status: number; reason?: string }) =>
      client.updateJointBidder({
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
