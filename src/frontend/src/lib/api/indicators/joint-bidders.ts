import { JointBiddersService } from "@proto/joint_bidders/v1/joint_bidders_pb";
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

export const getJointBiddersFn = createServerFn({ method: "POST" })
  .inputValidator((data: JointBiddersFilters) => data)
  .handler(async ({ data }) => {
    const client = createGoClient(JointBiddersService);
    return client.getJointBidders(data);
  });

export function useJointBidders(req: JointBiddersFilters | null) {
  const getJointBidders = useServerFn(getJointBiddersFn);
  return useQuery({
    queryKey: privateKey(QK, req),
    queryFn: () => getJointBidders({ data: req! }),
    enabled: !!req,
    placeholderData: (prev) => prev,
  });
}

export const getJointBiddersYearsFn = createServerFn({
  method: "GET",
}).handler(async () => {
  const client = createGoClient(JointBiddersService);
  return client.getAvailableYears({});
});

export function useJointBiddersYears() {
  const getJointBiddersYears = useServerFn(getJointBiddersYearsFn);
  return useQuery({
    queryKey: privateKey(QK, "years"),
    queryFn: () => getJointBiddersYears(),
    staleTime: Infinity,
  });
}

type JointBidderContractsInput = {
  participantBins: string[];
  year: number;
  pagination: PaginationInput;
};

export const getJointBidderContractsFn = createServerFn({ method: "POST" })
  .inputValidator((data: JointBidderContractsInput) => data)
  .handler(async ({ data }) => {
    const client = createGoClient(JointBiddersService);
    return client.getJointBidderContracts(data);
  });

export function useJointBidderContracts(
  req: JointBidderContractsInput,
  enabled: boolean,
) {
  const getJointBidderContracts = useServerFn(getJointBidderContractsFn);
  return useQuery({
    queryKey: privateKey(QK, "contracts", req),
    queryFn: () => getJointBidderContracts({ data: req }),
    enabled,
    placeholderData: (prev) => prev,
  });
}

export const updateJointBidderFn = createServerFn({ method: "POST" })
  .inputValidator(
    (data: { id: bigint; status: number; reason?: string }) => data,
  )
  .handler(async ({ data }) => {
    const client = createGoClient(JointBiddersService);
    return client.updateJointBidder(data);
  });

export function useUpdateJointBidder() {
  const qc = useQueryClient();
  const updateJointBidder = useServerFn(updateJointBidderFn);
  return useMutation({
    mutationFn: (vars: { id: bigint; status: number; reason?: string }) =>
      updateJointBidder({ data: vars }),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: privateKey(QK) });
      toast.success(m.toast_status_updated());
    },
    onError: (error) => toast.error(getErrorMessage(error)),
  });
}
