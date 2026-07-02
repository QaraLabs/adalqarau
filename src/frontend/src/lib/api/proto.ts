import type {
  PaginationRequest,
  SortCriteria,
  SortOptions,
} from "@proto/shared/v1/shared_pb";

export { AuthService } from "@proto/auth/v1/auth_pb";
export type { User } from "@proto/auth/v1/auth_pb";
export type { UserAction } from "@proto/admin/v1/admin_pb";
export { DeviationType } from "@proto/anomalous_prices/v1/anomalous_prices_pb";
export { CompanyRole } from "@proto/company_indicators/v1/company_indicators_pb";
export type {
  IndicatorCounts,
  IndicatorDetails,
  MyCompanyReport,
} from "@proto/company_indicators/v1/company_indicators_pb";
export {
  IndicatorStatus,
  Region,
  SortIndicator,
  SortOrder,
  UserRole,
} from "@proto/shared/v1/shared_pb";
export type {
  PageDescriptor,
  PaginationRequest,
  SortCriteria,
  SortOptions,
} from "@proto/shared/v1/shared_pb";
export { Indicator } from "@proto/unload_excel/v1/unload_excel_pb";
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
} from "@proto/visualization/v1/visualization_pb";

export type PaginationInput = Pick<PaginationRequest, "page" | "limit">;
export type SortCriteriaInput = Partial<
  Pick<SortCriteria, "sortField" | "indicator" | "sortOrder">
>;
export type SortOptionsInput = Partial<
  Pick<SortOptions, "customer" | "supplier" | "id">
>;
