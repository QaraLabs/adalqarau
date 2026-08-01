import { JointBiddersService } from "@proto/joint_bidders/v1/joint_bidders_pb";
import { useQuery } from "@tanstack/react-query";
import { createServerFn, useServerFn } from "@tanstack/react-start";
import type {
  CommonFiltersInput,
  PaginationInput,
  SortCriteriaInput,
} from "../proto";
import { privateKey } from "../query-keys";
import { createGoClient } from "../transport";

const QK = "joint-bidders";

export type JointBiddersFilters = {
  pagination: PaginationInput;
  commonFilters?: CommonFiltersInput;
  filterBins?: string[];
  participantCount?: number;
  minimumJointTenderCount?: number;
  sort?: SortCriteriaInput;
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

export const getJointBiddersFilterOptionsFn = createServerFn({
  method: "GET",
}).handler(async () => {
  const client = createGoClient(JointBiddersService);
  return client.getFilterOptions({});
});

export function useJointBiddersFilterOptions() {
  const getFilterOptions = useServerFn(getJointBiddersFilterOptionsFn);
  return useQuery({
    queryKey: privateKey(QK, "filter-options"),
    queryFn: () => getFilterOptions(),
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
