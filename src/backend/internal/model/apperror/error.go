// Package apperror defines transport-neutral failures returned by domain and
// application services. Presentation adapters decide how categories and
// reasons are exposed to users.
package apperror

import (
	"errors"
	"fmt"
)

// ErrAnalyticsNotBuilt means analytics has no published build yet: the window
// after a deploy to a new database, before the first nightly build. It is not an
// empty result: a count or a "not in the register" read through it would be
// false. A read that can be honestly empty handles it where it knows so;
// anything else fails with ReasonAnalyticsNotBuilt.
var ErrAnalyticsNotBuilt = errors.New("analytics has no published build yet")

// ErrAnalyticsOutdated means the published build was computed by another
// release and lacks a table or column this read needs: the window between a
// deploy and the build that follows it. Reads the build can answer are not
// affected. It is never an empty result.
var ErrAnalyticsOutdated = errors.New("the published analytics build is of another release")

type Category string

const (
	CategoryUnauthenticated  Category = "unauthenticated"
	CategoryPermissionDenied Category = "permission_denied"
	CategoryNotFound         Category = "not_found"
	CategoryInvalidArgument  Category = "invalid_argument"
	CategoryAlreadyExists    Category = "already_exists"
	CategoryInternal         Category = "internal"
)

// Reason names a failure in a stable, client-facing vocabulary. Clients localize
// by reason, so every value needs an error_reason_<value> message in each locale
// file under src/frontend/messages and an entry in
// src/frontend/src/lib/api/error-reasons.ts; catalog_test.go enforces this.
type Reason string

const (
	ReasonAuthenticationRequired          Reason = "authentication_required"
	ReasonAnalyticsNotBuilt               Reason = "analytics_not_built"
	ReasonAnalyticsOutdated               Reason = "analytics_outdated"
	ReasonAdminRequired                   Reason = "admin_required"
	ReasonAdminRightsRequired             Reason = "admin_rights_required"
	ReasonUsernameRequired                Reason = "username_required"
	ReasonUserNotFound                    Reason = "user_not_found"
	ReasonSelfDeletionForbidden           Reason = "self_deletion_forbidden"
	ReasonNewNameRequired                 Reason = "new_name_required"
	ReasonInvalidUserRegions              Reason = "invalid_user_regions"
	ReasonUserRegionsRequired             Reason = "user_regions_required"
	ReasonUnknownIndicator                Reason = "unknown_indicator"
	ReasonInvalidIndicator                Reason = "invalid_indicator"
	ReasonIndicatorUnavailable            Reason = "indicator_unavailable"
	ReasonAnomalyNotFound                 Reason = "anomaly_not_found"
	ReasonInvalidReportID                 Reason = "invalid_report_id"
	ReasonReportNotFound                  Reason = "report_not_found"
	ReasonInvalidUnloadID                 Reason = "invalid_unload_id"
	ReasonUnloadNotFound                  Reason = "unload_not_found"
	ReasonReportStorageUnavailable        Reason = "report_storage_unavailable"
	ReasonCompanyBINRequired              Reason = "company_bin_required"
	ReasonReportYearRequired              Reason = "report_year_required"
	ReasonReportIndicatorsUnavailable     Reason = "report_indicators_unavailable"
	ReasonReportRendererUnavailable       Reason = "report_renderer_unavailable"
	ReasonReportRenderingFailed           Reason = "report_rendering_failed"
	ReasonReportStorageFailed             Reason = "report_storage_failed"
	ReasonReportLinkFailed                Reason = "report_link_failed"
	ReasonCachedReportLinkFailed          Reason = "cached_report_link_failed"
	ReasonCompanyInformationFailed        Reason = "company_information_failed"
	ReasonCompanyAppearancesFailed        Reason = "company_appearances_failed"
	ReasonCompanySummaryFailed            Reason = "company_summary_failed"
	ReasonCompanyRiskIndexFailed          Reason = "company_risk_index_failed"
	ReasonInvalidPagination               Reason = "invalid_pagination"
	ReasonCounterpartyInformationFailed   Reason = "counterparty_information_failed"
	ReasonUserNotAuthenticated            Reason = "user_not_authenticated"
	ReasonReportListFailed                Reason = "report_list_failed"
	ReasonCronJobRequired                 Reason = "cron_job_required"
	ReasonEnabledCronJobNotFound          Reason = "enabled_cron_job_not_found"
	ReasonContractSumNegative             Reason = "contract_sum_negative"
	ReasonActualSumNegative               Reason = "actual_sum_negative"
	ReasonContractIDNegative              Reason = "contract_id_negative"
	ReasonRootContractIDNegative          Reason = "root_contract_id_negative"
	ReasonParentContractIDNegative        Reason = "parent_contract_id_negative"
	ReasonContractYearTypeIDNotPositive   Reason = "contract_year_type_id_not_positive"
	ReasonCustomerBINRequired             Reason = "customer_bin_required"
	ReasonSupplierBINRequired             Reason = "supplier_bin_required"
	ReasonCreatedAtRequired               Reason = "created_at_required"
	ReasonFinancialYearNotPositive        Reason = "financial_year_not_positive"
	ReasonFinancialYearOutOfRange         Reason = "financial_year_out_of_range"
	ReasonContractStatusIDNotPositive     Reason = "contract_status_id_not_positive"
	ReasonSubjectTypeIDNotPositive        Reason = "subject_type_id_not_positive"
	ReasonContractTypeIDNotPositive       Reason = "contract_type_id_not_positive"
	ReasonInvalidRegion                   Reason = "invalid_region"
	ReasonUnexpectedError                 Reason = "unexpected_error"
	ReasonRequestCanceled                 Reason = "request_canceled"
	ReasonAuthorizationTokenMissing       Reason = "authorization_token_missing"
	ReasonInvalidAuthorizationToken       Reason = "invalid_authorization_token"
	ReasonInvalidOrExpiredToken           Reason = "invalid_or_expired_token"
	ReasonViewerWriteDenied               Reason = "viewer_write_denied"
	ReasonExportsClearFailed              Reason = "exports_clear_failed"
	ReasonCompanyReportDeleteFailed       Reason = "company_report_delete_failed"
	ReasonUnloadDeleteFailed              Reason = "unload_delete_failed"
	ReasonUnloadListFailed                Reason = "unload_list_failed"
	ReasonJobsListFailed                  Reason = "jobs_list_failed"
	ReasonInvalidJobState                 Reason = "invalid_job_state"
	ReasonInvalidJobID                    Reason = "invalid_job_id"
	ReasonInvalidJobsCursor               Reason = "invalid_jobs_cursor"
	ReasonJobNotFound                     Reason = "job_not_found"
	ReasonJobRetryFailed                  Reason = "job_retry_failed"
	ReasonSyncQueuesNotReady              Reason = "sync_queues_not_ready"
	ReasonCronJobsListFailed              Reason = "cron_jobs_list_failed"
	ReasonIndicatorAccessFlagsListFailed  Reason = "indicator_access_flags_list_failed"
	ReasonCronJobRunFailed                Reason = "cron_job_run_failed"
	ReasonSyncPipelineUpdateFailed        Reason = "sync_pipeline_update_failed"
	ReasonIndicatorAccessFlagUpdateFailed Reason = "indicator_access_flag_update_failed"
	ReasonRegionsAccessDenied             Reason = "regions_access_denied"
	ReasonAnomalousPricesFailed           Reason = "anomalous_prices_failed"
	ReasonAnomalousPriceComparisonFailed  Reason = "anomalous_price_comparison_failed"
	ReasonUserDeleteFailed                Reason = "user_delete_failed"
	ReasonCurrentUserFailed               Reason = "current_user_failed"
	ReasonUserListFailed                  Reason = "user_list_failed"
	ReasonUserSearchFailed                Reason = "user_search_failed"
	ReasonUserRolesUpdateFailed           Reason = "user_roles_update_failed"
	ReasonUserNameUpdateFailed            Reason = "user_name_update_failed"
	ReasonUserRegionsUpdateFailed         Reason = "user_regions_update_failed"
	ReasonUnsupportedIndicator            Reason = "unsupported_indicator"
	ReasonCompanyReportFailed             Reason = "company_report_failed"
	ReasonCompanyIndicatorsFailed         Reason = "company_indicators_failed"
	ReasonAvailableYearsFailed            Reason = "available_years_failed"
	ReasonUserReportsFailed               Reason = "user_reports_failed"
	ReasonCompanySearchQueryTooShort      Reason = "company_search_query_too_short"
	ReasonCompanySearchFailed             Reason = "company_search_failed"
	ReasonRootContractIDsRequired         Reason = "root_contract_ids_required"
	ReasonRootContractsNotFound           Reason = "root_contracts_not_found"
	ReasonUserInformationFailed           Reason = "user_information_failed"
	ReasonIndicatorAccessCheckFailed      Reason = "indicator_access_check_failed"
	ReasonIndicatorStatsFailed            Reason = "indicator_stats_failed"
	ReasonTooFewParticipants              Reason = "too_few_participants"
	ReasonInvalidMonth                    Reason = "invalid_month"
	ReasonContractsFailed                 Reason = "contracts_failed"
	ReasonPartnershipFiltersUnavailable   Reason = "partnership_filters_unavailable"
	ReasonPartnershipBINsRequired         Reason = "partnership_bins_required"
	ReasonTradeMethodsFailed              Reason = "trade_methods_failed"
	ReasonRegionAccessDenied              Reason = "region_access_denied"
	ReasonRiskIndicatorsFailed            Reason = "risk_indicators_failed"
	ReasonInvalidContractID               Reason = "invalid_contract_id"
	ReasonContractNotFound                Reason = "contract_not_found"
	ReasonContractExecutionFailed         Reason = "contract_execution_failed"
	ReasonFilterOptionsFailed             Reason = "filter_options_failed"
	ReasonIndicatorWeightsFailed          Reason = "indicator_weights_failed"
	ReasonInvalidDateRange                Reason = "invalid_date_range"
	ReasonSuspiciousScoreHistoryFailed    Reason = "suspicious_score_history_failed"
	ReasonInvalidFilter                   Reason = "invalid_filter"
	ReasonUnknownContractStatus           Reason = "unknown_contract_status"
	ReasonSuspiciousContractsFailed       Reason = "suspicious_contracts_failed"
	ReasonRecalculationStatusFailed       Reason = "recalculation_status_failed"
	ReasonInvalidUpdateDateRange          Reason = "invalid_update_date_range"
	ReasonInvalidMinScore                 Reason = "invalid_min_score"
	ReasonInvalidMaxScore                 Reason = "invalid_max_score"
	ReasonMinScoreAboveMaxScore           Reason = "min_score_above_max_score"
	ReasonInvalidConnectionCode           Reason = "invalid_connection_code"
	ReasonTelegramConnectFailed           Reason = "telegram_connect_failed"
	ReasonUnloadIDRequired                Reason = "unload_id_required"
	ReasonUserUnresolved                  Reason = "user_unresolved"
	ReasonUnloadCancelFailed              Reason = "unload_cancel_failed"
	ReasonUnloadCreateFailed              Reason = "unload_create_failed"
	ReasonInvalidUnloadData               Reason = "invalid_unload_data"
	ReasonUnloadParamsRequired            Reason = "unload_params_required"
	ReasonUnloadCreateDenied              Reason = "unload_create_denied"
	ReasonInvalidSort                     Reason = "invalid_sort"
	ReasonInvalidRequest                  Reason = "invalid_request"
	ReasonUnloadDownloadFailed            Reason = "unload_download_failed"
	ReasonAdminOnly                       Reason = "admin_only"
	ReasonInvalidYearRange                Reason = "invalid_year_range"
	ReasonPublicYearsRestricted           Reason = "public_years_restricted"
	ReasonCompanyGraphFailed              Reason = "company_graph_failed"
	ReasonInvalidGroupSize                Reason = "invalid_group_size"
	ReasonHighRiskCobiddersFailed         Reason = "high_risk_cobidders_failed"
	ReasonIndicatorsByRegionFailed        Reason = "indicators_by_region_failed"
	ReasonIndicatorsByYearFailed          Reason = "indicators_by_year_failed"
	ReasonProtectedIndicatorsByYearFailed Reason = "protected_indicators_by_year_failed"
	ReasonMarketStatsFailed               Reason = "market_stats_failed"
	ReasonProcurementByTradeMethodFailed  Reason = "procurement_by_trade_method_failed"
	ReasonRegionRequired                  Reason = "region_required"
	ReasonRegionalTrendsFailed            Reason = "regional_trends_failed"
	ReasonTenderCompetitionFailed         Reason = "tender_competition_failed"
	ReasonTenderDistributionFailed        Reason = "tender_distribution_failed"
	ReasonRequestContextFailed            Reason = "request_context_failed"
	ReasonSingleSortFieldRequired         Reason = "single_sort_field_required"
	ReasonUnsupportedSortField            Reason = "unsupported_sort_field"
)

type Error struct {
	category Category
	reason   Reason
	cause    error
}

func New(category Category, reason Reason, cause error) error {
	return &Error{category: category, reason: reason, cause: cause}
}

func (e *Error) Error() string {
	if e.cause != nil {
		return e.cause.Error()
	}
	return fmt.Sprintf("application error: %s: %s", e.category, e.reason)
}

func (e *Error) Unwrap() error      { return e.cause }
func (e *Error) Category() Category { return e.category }
func (e *Error) Reason() Reason     { return e.reason }
func (e *Error) Cause() error       { return e.cause }

// Constructor builds an application error of one category.
type Constructor func(cause error, reason Reason) error

// Wrap classifies err for the client. An err that already carries an application
// error keeps its category and reason; any other err, including nil, becomes a
// new application error built by fallback.
func Wrap(err error, reason Reason, fallback Constructor) error {
	if _, ok := errors.AsType[*Error](err); ok {
		return err
	}
	return fallback(err, reason)
}

func Unauthorized(cause error, reason Reason) error {
	return New(CategoryUnauthenticated, reason, cause)
}

func AccessDenied(cause error, reason Reason) error {
	return New(CategoryPermissionDenied, reason, cause)
}

func NotFound(cause error, reason Reason) error {
	return New(CategoryNotFound, reason, cause)
}

func BadRequest(cause error, reason Reason) error {
	return New(CategoryInvalidArgument, reason, cause)
}

func AlreadyExists(cause error, reason Reason) error {
	return New(CategoryAlreadyExists, reason, cause)
}

func Internal(cause error, reason Reason) error {
	return New(CategoryInternal, reason, cause)
}
