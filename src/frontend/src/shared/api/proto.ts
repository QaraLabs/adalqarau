import type {
  PaginationRequest,
  SortCriteria,
  SortOptions,
} from "@/gen/shared/v1/shared_pb";

export { AuthService } from "@/gen/auth/v1/auth_pb";
export type { User } from "@/gen/auth/v1/auth_pb";
export { RefreshState, RefreshTarget } from "@/gen/admin/v1/admin_pb";
export type { UserAction } from "@/gen/admin/v1/admin_pb";
export { DeviationType } from "@/gen/anomalous_prices/v1/anomalous_prices_pb";
export { CompanyRole } from "@/gen/company_indicators/v1/company_indicators_pb";
export type {
  IndicatorCounts,
  IndicatorDetails,
  MyCompanyReport,
} from "@/gen/company_indicators/v1/company_indicators_pb";
export {
  IndicatorStatus,
  Region,
  SortIndicator,
  SortOrder,
  UserRole,
} from "@/gen/shared/v1/shared_pb";
export type {
  PageDescriptor,
  PaginationRequest,
  SortCriteria,
  SortOptions,
} from "@/gen/shared/v1/shared_pb";
export { Indicator, Priority } from "@/gen/unload_excel/v1/unload_excel_pb";
export type {
  HighRiskYearStats,
  IndicatorStatusCounts,
  IndicatorYearData,
  MarketYearStats,
  ParticipantCountBucket,
  RegionIndicatorData,
  TenderCompetitionYearStats,
  TradeMethodData,
  YearCount,
} from "@/gen/visualization/v1/visualization_pb";

export type PaginationInput = Pick<PaginationRequest, "page" | "limit">;
export type SortCriteriaInput = Partial<
  Pick<SortCriteria, "sortField" | "indicator" | "sortOrder">
>;
export type SortOptionsInput = Partial<
  Pick<SortOptions, "customer" | "supplier" | "id">
>;
