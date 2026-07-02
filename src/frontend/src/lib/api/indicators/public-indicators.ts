import { AcceleratedPaymentsService } from "@proto/accelerated_payments/v1/accelerated_payments_pb";
import {
  AnomalousPricesService,
  DeviationType,
} from "@proto/anomalous_prices/v1/anomalous_prices_pb";
import { ContractFragmentationService } from "@proto/contract_fragmentation/v1/contract_fragmentation_pb";
import { ContractSumIncreaseService } from "@proto/contract_sum_increase/v1/contract_sum_increase_pb";
import { JointBiddersService } from "@proto/joint_bidders/v1/joint_bidders_pb";
import { MinimalDumpingService } from "@proto/minimal_dumping/v1/minimal_dumping_pb";
import { PartnershipIntensityService } from "@proto/partnership_intensity/v1/partnership_intensity_pb";
import { SuperDumpingService } from "@proto/super_dumping/v1/super_dumping_pb";
import { useQuery } from "@tanstack/react-query";
import { createServerFn, useServerFn } from "@tanstack/react-start";
import type {
  PaginationInput,
  SortCriteriaInput,
  SortOptionsInput,
} from "../proto";
import { publicKey } from "../query-keys";
import { createGoClient } from "../transport";

const STALE = 10 * 60 * 1000;

export { DeviationType };

export type PublicContractSumIncreaseFilters = {
  pagination: PaginationInput;
  searchText?: SortOptionsInput;
  year: number;
  status?: number;
  sortCriteria?: SortCriteriaInput[];
  faktTradeMethod?: string;
};

export type PublicContractFragmentationFilters = {
  pagination: PaginationInput;
  searchText?: SortOptionsInput;
  year: number;
  status?: number;
  faktTradeMethod?: string;
  truCode?: string;
  sortCriteria?: SortCriteriaInput[];
};

export type PublicDumpingFilters = {
  pagination: PaginationInput;
  searchText?: SortOptionsInput;
  year: number;
  status?: number;
  sortCriteria?: SortCriteriaInput[];
  faktTradeMethod?: string;
};

export type PublicAcceleratedPaymentsFilters = {
  pagination: PaginationInput;
  searchText?: SortOptionsInput;
  year: number;
  status?: number;
  sortCriteria?: SortCriteriaInput[];
};

export type PublicAnomalousPricesFilters = {
  pagination: PaginationInput;
  searchText?: SortOptionsInput;
  year: number;
  status?: number;
  truCode?: string;
  deviationType?: number;
  extremeDeviationThreshold?: number;
  sortCriteria?: SortCriteriaInput[];
};

export type PublicPartnershipIntensityFilters = {
  pagination: PaginationInput;
  searchText?: SortOptionsInput;
  year: number;
  status?: number;
  sortCriteria?: SortCriteriaInput[];
};

export type PublicJointBiddersFilters = {
  pagination: PaginationInput;
  searchText?: SortOptionsInput;
  year: number;
  status?: number;
  filterBins?: string[];
  participantCount?: number;
  sortCriteria?: SortCriteriaInput[];
};

export const getPublicContractSumIncreasesFn = createServerFn({
  method: "POST",
})
  .inputValidator((data: PublicContractSumIncreaseFilters) => data)
  .handler(async ({ data }) =>
    createGoClient(ContractSumIncreaseService, {
      private: false,
    }).getContractSumIncreases(data),
  );

export function usePublicContractSumIncreases(
  req: PublicContractSumIncreaseFilters,
) {
  const getPublicContractSumIncreases = useServerFn(
    getPublicContractSumIncreasesFn,
  );
  return useQuery({
    queryKey: publicKey("public-indicator", "contract-sum-increase", req),
    queryFn: () => getPublicContractSumIncreases({ data: req }),
    placeholderData: (prev) => prev,
    staleTime: STALE,
  });
}

export const getPublicContractSumIncreaseFaktTradeMethodsFn = createServerFn({
  method: "GET",
}).handler(async () =>
  createGoClient(ContractSumIncreaseService, {
    private: false,
  }).getContractSumIncreaseFaktTradeMethods({}),
);

export function usePublicContractSumIncreaseFaktTradeMethods() {
  const getPublicContractSumIncreaseFaktTradeMethods = useServerFn(
    getPublicContractSumIncreaseFaktTradeMethodsFn,
  );
  return useQuery({
    queryKey: publicKey("public-indicator", "contract-sum-increase-methods"),
    queryFn: () => getPublicContractSumIncreaseFaktTradeMethods(),
    staleTime: Infinity,
  });
}

export const getPublicContractFragmentationsFn = createServerFn({
  method: "POST",
})
  .inputValidator((data: PublicContractFragmentationFilters) => data)
  .handler(async ({ data }) =>
    createGoClient(ContractFragmentationService, {
      private: false,
    }).getContractFragmentations(data),
  );

export function usePublicContractFragmentations(
  req: PublicContractFragmentationFilters,
) {
  const getPublicContractFragmentations = useServerFn(
    getPublicContractFragmentationsFn,
  );
  return useQuery({
    queryKey: publicKey("public-indicator", "contract-fragmentation", req),
    queryFn: () => getPublicContractFragmentations({ data: req }),
    placeholderData: (prev) => prev,
    staleTime: STALE,
  });
}

export const getPublicContractFragmentationFaktTradeMethodsFn = createServerFn({
  method: "GET",
}).handler(async () =>
  createGoClient(ContractFragmentationService, {
    private: false,
  }).getContractFragmentationFaktTradeMethods({}),
);

export function usePublicContractFragmentationFaktTradeMethods() {
  const getPublicContractFragmentationFaktTradeMethods = useServerFn(
    getPublicContractFragmentationFaktTradeMethodsFn,
  );
  return useQuery({
    queryKey: publicKey("public-indicator", "contract-fragmentation-methods"),
    queryFn: () => getPublicContractFragmentationFaktTradeMethods(),
    staleTime: Infinity,
  });
}

export const getPublicSuperDumpingContractsFn = createServerFn({
  method: "POST",
})
  .inputValidator((data: PublicDumpingFilters) => data)
  .handler(async ({ data }) =>
    createGoClient(SuperDumpingService, {
      private: false,
    }).getSuperDumpingContracts(data),
  );

export function usePublicSuperDumpingContracts(req: PublicDumpingFilters) {
  const getPublicSuperDumpingContracts = useServerFn(
    getPublicSuperDumpingContractsFn,
  );
  return useQuery({
    queryKey: publicKey("public-indicator", "super-dumping", req),
    queryFn: () => getPublicSuperDumpingContracts({ data: req }),
    placeholderData: (prev) => prev,
    staleTime: STALE,
  });
}

export const getPublicSuperDumpingFaktTradeMethodsFn = createServerFn({
  method: "GET",
}).handler(async () =>
  createGoClient(SuperDumpingService, {
    private: false,
  }).getSuperDumpingFaktTradeMethods({}),
);

export function usePublicSuperDumpingFaktTradeMethods() {
  const getPublicSuperDumpingFaktTradeMethods = useServerFn(
    getPublicSuperDumpingFaktTradeMethodsFn,
  );
  return useQuery({
    queryKey: publicKey("public-indicator", "super-dumping-methods"),
    queryFn: () => getPublicSuperDumpingFaktTradeMethods(),
    staleTime: Infinity,
  });
}

export const getPublicMinimalDumpingContractsFn = createServerFn({
  method: "POST",
})
  .inputValidator((data: PublicDumpingFilters) => data)
  .handler(async ({ data }) =>
    createGoClient(MinimalDumpingService, {
      private: false,
    }).getMinimalDumpingContracts(data),
  );

export function usePublicMinimalDumpingContracts(req: PublicDumpingFilters) {
  const getPublicMinimalDumpingContracts = useServerFn(
    getPublicMinimalDumpingContractsFn,
  );
  return useQuery({
    queryKey: publicKey("public-indicator", "minimal-dumping", req),
    queryFn: () => getPublicMinimalDumpingContracts({ data: req }),
    placeholderData: (prev) => prev,
    staleTime: STALE,
  });
}

export const getPublicMinimalDumpingFaktTradeMethodsFn = createServerFn({
  method: "GET",
}).handler(async () =>
  createGoClient(MinimalDumpingService, {
    private: false,
  }).getMinimalDumpingFaktTradeMethods({}),
);

export function usePublicMinimalDumpingFaktTradeMethods() {
  const getPublicMinimalDumpingFaktTradeMethods = useServerFn(
    getPublicMinimalDumpingFaktTradeMethodsFn,
  );
  return useQuery({
    queryKey: publicKey("public-indicator", "minimal-dumping-methods"),
    queryFn: () => getPublicMinimalDumpingFaktTradeMethods(),
    staleTime: Infinity,
  });
}

export const getPublicAcceleratedPaymentsFn = createServerFn({ method: "POST" })
  .inputValidator((data: PublicAcceleratedPaymentsFilters) => data)
  .handler(async ({ data }) =>
    createGoClient(AcceleratedPaymentsService, {
      private: false,
    }).getAcceleratedPayments(data),
  );

export function usePublicAcceleratedPayments(
  req: PublicAcceleratedPaymentsFilters,
) {
  const getPublicAcceleratedPayments = useServerFn(
    getPublicAcceleratedPaymentsFn,
  );
  return useQuery({
    queryKey: publicKey("public-indicator", "accelerated-payments", req),
    queryFn: () => getPublicAcceleratedPayments({ data: req }),
    placeholderData: (prev) => prev,
    staleTime: STALE,
  });
}

export const getPublicAnomalousPricesFn = createServerFn({ method: "POST" })
  .inputValidator((data: PublicAnomalousPricesFilters) => data)
  .handler(async ({ data }) =>
    createGoClient(AnomalousPricesService, {
      private: false,
    }).getAnomalousPrices(data),
  );

export function usePublicAnomalousPrices(req: PublicAnomalousPricesFilters) {
  const getPublicAnomalousPrices = useServerFn(getPublicAnomalousPricesFn);
  return useQuery({
    queryKey: publicKey("public-indicator", "anomalous-prices", req),
    queryFn: () => getPublicAnomalousPrices({ data: req }),
    placeholderData: (prev) => prev,
    staleTime: STALE,
  });
}

export const getPublicPartnershipIntensitiesFn = createServerFn({
  method: "POST",
})
  .inputValidator((data: PublicPartnershipIntensityFilters) => data)
  .handler(async ({ data }) =>
    createGoClient(PartnershipIntensityService, {
      private: false,
    }).getPartnershipIntensities(data),
  );

export function usePublicPartnershipIntensities(
  req: PublicPartnershipIntensityFilters,
) {
  const getPublicPartnershipIntensities = useServerFn(
    getPublicPartnershipIntensitiesFn,
  );
  return useQuery({
    queryKey: publicKey("public-indicator", "partnership-intensity", req),
    queryFn: () => getPublicPartnershipIntensities({ data: req }),
    placeholderData: (prev) => prev,
    staleTime: STALE,
  });
}

export const getPublicJointBiddersFn = createServerFn({ method: "POST" })
  .inputValidator((data: PublicJointBiddersFilters) => data)
  .handler(async ({ data }) =>
    createGoClient(JointBiddersService, {
      private: false,
    }).getJointBidders(data),
  );

export function usePublicJointBidders(req: PublicJointBiddersFilters) {
  const getPublicJointBidders = useServerFn(getPublicJointBiddersFn);
  return useQuery({
    queryKey: publicKey("public-indicator", "joint-bidders", req),
    queryFn: () => getPublicJointBidders({ data: req }),
    placeholderData: (prev) => prev,
    staleTime: STALE,
  });
}
