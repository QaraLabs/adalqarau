import type { components } from "./schema";

export type APIError = {
  data: {
    humanReadable: string;
  };
  error: string;
};

export type User = components["schemas"]["auth.v1.User"];

export type Company =
  | components["schemas"]["shared.v1.Customer"]
  | components["schemas"]["shared.v1.Supplier"];

export type Contract = components["schemas"]["shared.v1.Contract"];

export type IndicatorStatus =
  components["schemas"]["contract_sum_increase.v1.UpdateContractSumIncreaseRequest"]["status"];

export type Indicator =
  | "CONTRACT_SUM_INCREASE"
  | "CONTRACT_FRAGMENTATION"
  | "PARTNERSHIP_INTENSITY"
  | "ACCELERATED_PAYMENTS"
  | "SUPER_DUMPING"
  | "MINIMAL_DUMPING"
  | "JOINT_BIDDERS"
  | "COMPANY_INDICATORS"
  | "COMPANY_SEARCH"
  | "ANOMALOUS_PRICES"
  | "CONTRACT_FRAGMENTATION";

export type ContractFragmentationRequest = {
  page?: number;
  limit?: number;
  searchText?: {
    customer?: string;
    supplier?: string;
    id?: string;
  };
  year?: number;
  sortCriteria?: {
    sortField: string;
    indicator: SortIndicator;
    sortOrder: SortOrder;
  }[];
  faktTradeMethod?: string;
  pagination?: {
    page?: number;
    limit?: number;
  };
  status?: IndicatorStatus;
  truCode?: string;
};

export type ContractFragmentation = {
  id: string | number;
  customerBin?: string;
  supplierBin?: string;
  customer?: Company;
  supplier?: Company;
  refEnstruCode?: string;
  refEnstruName?: string | null;
  refEnstruDesc?: string | null;
  refEnstruExtraDesc?: string | null;
  faktTradeMethod?: string;
  regionId?: number;
  year?: number;
  monthStart?: number;
  monthEnd?: number;
  totalSum?: number;
  avgMonthSum?: number;
  monthsCount?: number;
  contractCount?: number;
  monthSums?: Record<string, number>;
  status: IndicatorStatus;
  reason?: string | null;
  assignedToName?: string | null;
  contracts?: ContractFragmentationContract[];
};

export type ContractFragmentationContract = {
  id: string | number;
  contractNumberSys?: string;
  contractDate?: string;
  contractSum?: number;
  faktSum?: number;
  paySum?: number;
  payDate?: string;
  payments?: ContractFragmentationPayment[];
};

export type ContractFragmentationPayment = {
  payDate?: string;
  paySum?: number;
};

export type ContractFragmentationsResponse = {
  contractFragmentations: ContractFragmentation[];
  page?: {
    totalPages?: number;
  };
};

export type ContractFragmentationFaktTradeMethodsResponse = {
  faktTradeMethods?: string[];
};

export type ContractFragmentationYearsResponse = {
  years?: number[];
};

export type UpdateContractFragmentationRequest = {
  id: string | number;
  status: IndicatorStatus;
  reason?: string;
  assignedTo?: string;
};

export type SortIndicator =
  components["schemas"]["shared.v1.SortCriteria"]["indicator"];

export type SortOrder =
  components["schemas"]["shared.v1.SortCriteria"]["sortOrder"];

export type SortOptions = keyof components["schemas"]["shared.v1.SortOptions"];

export type UnloadPriority =
  components["schemas"]["unload_excel.v1.UnloadInfo"]["priority"];

export type UnloadIndicator =
  components["schemas"]["unload_excel.v1.UnloadInfo"]["indicator"];

export type UnloadStatus =
  components["schemas"]["unload_excel.v1.UnloadInfo"]["status"];

// Note: UserAction requires schema regeneration (npm run openapi-local)
export type UserAction = components["schemas"]["admin.v1.UserAction"];

export type SortField =
  // shared
  | "ID"
  //
  | "FIRST_ID"
  | "LAST_ID"
  | "CONTRACT_SUM_DIFF_PERCENT"
  | "FAKT_SUM_DIFF_PERCENT"
  | "FAKT_TRADE_NAME"
  //
  | "CUSTOMER_PERCENTAGE"
  | "SUPPLIER_PERCENTAGE"
  | "COUNT"
  | "CUSTOMER_BIN"
  | "SUPPLIER_BIN"
  //
  | "CONTRACT_NUMBER_SYS"
  | "CRDATE"
  | "PAY_DATE"
  | "PAY_SUM"
  //
  | "DUMPING_PERCENTAGE"
  | "TOTAL_PLANNED_SUM"
  | "TOTAL_CONTRACT_SUM"
  // frequent_cobidders
  | "JOINT_TENDER_COUNT"
  | "PARTICIPANT_1_PERCENTAGE"
  | "PARTICIPANT_2_PERCENTAGE"
  | "PARTICIPANT_3_PERCENTAGE"
  | "PARTICIPANT_4_PERCENTAGE"
  | "MAX_PERCENTAGE"
  | "PARTICIPANT_BIN_1"
  | "PARTICIPANT_BIN_2"
  | "PARTICIPANT_BIN_3"
  | "PARTICIPANT_BIN_4"
  // anomalous_prices
  | "DEVIATION_PERCENTAGE"
  | "ACTUAL_PRICE"
  | "ENSTRU_MEDIAN_PRICE"
  | "GOSZAKUP_MEDIAN_PRICE"
  | "ENSTRU_DEVIATION_PERCENTAGE"
  | "GOSZAKUP_DEVIATION_PERCENTAGE"
  // contract_fragmentation
  | "TOTAL_SUM";
