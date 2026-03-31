import { createClient } from "@connectrpc/connect";
import { useQuery } from "@tanstack/react-query";
import { AcceleratedPaymentsService } from "@/gen/accelerated_payments/v1/accelerated_payments_pb";
import {
  AnomalousPricesService,
  DeviationType,
} from "@/gen/anomalous_prices/v1/anomalous_prices_pb";
import { ContractFragmentationService } from "@/gen/contract_fragmentation/v1/contract_fragmentation_pb";
import { ContractSumIncreaseService } from "@/gen/contract_sum_increase/v1/contract_sum_increase_pb";
import { JointBiddersService } from "@/gen/joint_bidders/v1/joint_bidders_pb";
import { MinimalDumpingService } from "@/gen/minimal_dumping/v1/minimal_dumping_pb";
import { PartnershipIntensityService } from "@/gen/partnership_intensity/v1/partnership_intensity_pb";
import { SuperDumpingService } from "@/gen/super_dumping/v1/super_dumping_pb";
import type {
  PaginationInput,
  SortCriteriaInput,
  SortOptionsInput,
} from "../proto";
import { publicKey } from "../query-keys";
import { publicTransport } from "../transport";

const STALE = 10 * 60 * 1000;

const acceleratedPaymentsClient = createClient(
  AcceleratedPaymentsService,
  publicTransport,
);
const anomalousPricesClient = createClient(
  AnomalousPricesService,
  publicTransport,
);
const contractFragmentationClient = createClient(
  ContractFragmentationService,
  publicTransport,
);
const contractSumIncreaseClient = createClient(
  ContractSumIncreaseService,
  publicTransport,
);
const jointBiddersClient = createClient(JointBiddersService, publicTransport);
const minimalDumpingClient = createClient(
  MinimalDumpingService,
  publicTransport,
);
const partnershipIntensityClient = createClient(
  PartnershipIntensityService,
  publicTransport,
);
const superDumpingClient = createClient(SuperDumpingService, publicTransport);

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

export function usePublicContractSumIncreases(
  req: PublicContractSumIncreaseFilters,
) {
  return useQuery({
    queryKey: publicKey("public-indicator", "contract-sum-increase", req),
    queryFn: () => contractSumIncreaseClient.getContractSumIncreases(req),
    placeholderData: (prev) => prev,
    staleTime: STALE,
  });
}

export function usePublicContractSumIncreaseFaktTradeMethods() {
  return useQuery({
    queryKey: publicKey("public-indicator", "contract-sum-increase-methods"),
    queryFn: () =>
      contractSumIncreaseClient.getContractSumIncreaseFaktTradeMethods({}),
    staleTime: Infinity,
  });
}

export function usePublicContractFragmentations(
  req: PublicContractFragmentationFilters,
) {
  return useQuery({
    queryKey: publicKey("public-indicator", "contract-fragmentation", req),
    queryFn: () => contractFragmentationClient.getContractFragmentations(req),
    placeholderData: (prev) => prev,
    staleTime: STALE,
  });
}

export function usePublicContractFragmentationFaktTradeMethods() {
  return useQuery({
    queryKey: publicKey("public-indicator", "contract-fragmentation-methods"),
    queryFn: () =>
      contractFragmentationClient.getContractFragmentationFaktTradeMethods({}),
    staleTime: Infinity,
  });
}

export function usePublicSuperDumpingContracts(req: PublicDumpingFilters) {
  return useQuery({
    queryKey: publicKey("public-indicator", "super-dumping", req),
    queryFn: () => superDumpingClient.getSuperDumpingContracts(req),
    placeholderData: (prev) => prev,
    staleTime: STALE,
  });
}

export function usePublicSuperDumpingFaktTradeMethods() {
  return useQuery({
    queryKey: publicKey("public-indicator", "super-dumping-methods"),
    queryFn: () => superDumpingClient.getSuperDumpingFaktTradeMethods({}),
    staleTime: Infinity,
  });
}

export function usePublicMinimalDumpingContracts(req: PublicDumpingFilters) {
  return useQuery({
    queryKey: publicKey("public-indicator", "minimal-dumping", req),
    queryFn: () => minimalDumpingClient.getMinimalDumpingContracts(req),
    placeholderData: (prev) => prev,
    staleTime: STALE,
  });
}

export function usePublicMinimalDumpingFaktTradeMethods() {
  return useQuery({
    queryKey: publicKey("public-indicator", "minimal-dumping-methods"),
    queryFn: () => minimalDumpingClient.getMinimalDumpingFaktTradeMethods({}),
    staleTime: Infinity,
  });
}

export function usePublicAcceleratedPayments(
  req: PublicAcceleratedPaymentsFilters,
) {
  return useQuery({
    queryKey: publicKey("public-indicator", "accelerated-payments", req),
    queryFn: () => acceleratedPaymentsClient.getAcceleratedPayments(req),
    placeholderData: (prev) => prev,
    staleTime: STALE,
  });
}

export function usePublicAnomalousPrices(req: PublicAnomalousPricesFilters) {
  return useQuery({
    queryKey: publicKey("public-indicator", "anomalous-prices", req),
    queryFn: () => anomalousPricesClient.getAnomalousPrices(req),
    placeholderData: (prev) => prev,
    staleTime: STALE,
  });
}

export function usePublicPartnershipIntensities(
  req: PublicPartnershipIntensityFilters,
) {
  return useQuery({
    queryKey: publicKey("public-indicator", "partnership-intensity", req),
    queryFn: () => partnershipIntensityClient.getPartnershipIntensities(req),
    placeholderData: (prev) => prev,
    staleTime: STALE,
  });
}

export function usePublicJointBidders(req: PublicJointBiddersFilters) {
  return useQuery({
    queryKey: publicKey("public-indicator", "joint-bidders", req),
    queryFn: () => jointBiddersClient.getJointBidders(req),
    placeholderData: (prev) => prev,
    staleTime: STALE,
  });
}
