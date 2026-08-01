import type {
  CommonFilters,
  PaginationRequest,
  SearchFilter,
  SortCriteria,
} from "@proto/shared/v1/shared_pb";

export { AuthService } from "@proto/auth/v1/auth_pb";
export type { User } from "@proto/auth/v1/auth_pb";
export { DeviationType } from "@proto/anomalous_prices/v1/anomalous_prices_pb";
export { CompanyRole } from "@proto/company_indicators/v1/company_indicators_pb";
export type {
  IndicatorCounts,
  IndicatorDetails,
  MyCompanyReport,
} from "@proto/company_indicators/v1/company_indicators_pb";
export {
  Region,
  SortIndicator,
  SortOrder,
  UserRole,
} from "@proto/shared/v1/shared_pb";
export type {
  PageDescriptor,
  PaginationRequest,
  SearchFilter,
  SortCriteria,
} from "@proto/shared/v1/shared_pb";
export { Indicator } from "@proto/unload_excel/v1/unload_excel_pb";
export type {
  HighRiskYearStats,
  IndicatorYearData,
  MarketYearStats,
  ParticipantCountBucket,
  RegionIndicatorData,
  TenderCompetitionYearStats,
  TradeMethodData,
  YearCount,
} from "@proto/visualization/v1/visualization_pb";

export type PaginationInput = Pick<PaginationRequest, "page" | "limit">;
export type SortCriteriaInput = Partial<
  Pick<SortCriteria, "sortField" | "indicator" | "sortOrder">
>;
export type SearchFilterInput = Partial<
  Pick<
    SearchFilter,
    | "customer"
    | "supplier"
    | "id"
    | "customerBin"
    | "supplierBin"
    | "contractId"
    | "tenderId"
  >
>;
export type CommonFiltersInput = Partial<
  Pick<CommonFilters, "years" | "months" | "regions" | "tradeMethods">
> & { search?: SearchFilterInput };
