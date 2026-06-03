import { createClient } from "@connectrpc/connect";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { toast } from "sonner";
import { JointBiddersService } from "@/gen/joint_bidders/v1/joint_bidders_pb";
import { m } from "@/paraglide/messages.js";
import type {
  PaginationInput,
  SortCriteriaInput,
  SortOptionsInput,
} from "../proto";
import { getErrorMessage } from "../errors";
import { privateKey } from "../query-keys";
import { transport } from "../transport";

const client = createClient(JointBiddersService, transport);
const QK = "joint-bidders";

export type JointBiddersFilters = {
  pagination: PaginationInput;
  searchText?: SortOptionsInput;
  year: number;
  status?: number;
  filterBins?: string[];
  participantCount?: number;
  sortCriteria?: SortCriteriaInput[];
};

export function useJointBidders(req: JointBiddersFilters) {
  return useQuery({
    queryKey: privateKey(QK, req),
    queryFn: () => client.getJointBidders(req),
    placeholderData: (prev) => prev,
  });
}

export function useJointBiddersYears() {
  return useQuery({
    queryKey: privateKey(QK, "years"),
    queryFn: () => client.getAvailableYears({}),
    staleTime: Infinity,
  });
}

export function useJointBidderContracts(
  req: {
    participantBins: string[];
    year: number;
    pagination: PaginationInput;
  },
  enabled: boolean,
) {
  return useQuery({
    queryKey: privateKey(QK, "contracts", req),
    queryFn: () => client.getJointBidderContracts(req),
    enabled,
    placeholderData: (prev) => prev,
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
      qc.invalidateQueries({ queryKey: privateKey(QK) });
      toast.success(m.toast_status_updated());
    },
    onError: (error) => toast.error(getErrorMessage(error)),
  });
}
