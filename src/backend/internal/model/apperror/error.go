// Package apperror defines transport-neutral failures returned by domain and
// application services. Presentation adapters decide how categories and
// reasons are exposed to users.
package apperror

import "fmt"

type Category string

const (
	CategoryUnauthenticated  Category = "unauthenticated"
	CategoryPermissionDenied Category = "permission_denied"
	CategoryNotFound         Category = "not_found"
	CategoryInvalidArgument  Category = "invalid_argument"
	CategoryAlreadyExists    Category = "already_exists"
	CategoryInternal         Category = "internal"
)

type Reason string

const (
	ReasonAuthenticationRequired        Reason = "authentication_required"
	ReasonAdminRequired                 Reason = "admin_required"
	ReasonAdminRightsRequired           Reason = "admin_rights_required"
	ReasonUsernameRequired              Reason = "username_required"
	ReasonUserNotFound                  Reason = "user_not_found"
	ReasonSelfDeletionForbidden         Reason = "self_deletion_forbidden"
	ReasonNewNameRequired               Reason = "new_name_required"
	ReasonInvalidUserRegions            Reason = "invalid_user_regions"
	ReasonUnknownIndicator              Reason = "unknown_indicator"
	ReasonInvalidIndicator              Reason = "invalid_indicator"
	ReasonIndicatorUnavailable          Reason = "indicator_unavailable"
	ReasonAnomalyNotFound               Reason = "anomaly_not_found"
	ReasonInvalidReportID               Reason = "invalid_report_id"
	ReasonReportNotFound                Reason = "report_not_found"
	ReasonInvalidUnloadID               Reason = "invalid_unload_id"
	ReasonUnloadNotFound                Reason = "unload_not_found"
	ReasonReportStorageUnavailable      Reason = "report_storage_unavailable"
	ReasonCompanyBINRequired            Reason = "company_bin_required"
	ReasonReportYearRequired            Reason = "report_year_required"
	ReasonReportIndicatorsUnavailable   Reason = "report_indicators_unavailable"
	ReasonReportRendererUnavailable     Reason = "report_renderer_unavailable"
	ReasonReportRenderingFailed         Reason = "report_rendering_failed"
	ReasonReportStorageFailed           Reason = "report_storage_failed"
	ReasonReportLinkFailed              Reason = "report_link_failed"
	ReasonCachedReportLinkFailed        Reason = "cached_report_link_failed"
	ReasonCompanyInformationFailed      Reason = "company_information_failed"
	ReasonCompanyAppearancesFailed      Reason = "company_appearances_failed"
	ReasonCompanySummaryFailed          Reason = "company_summary_failed"
	ReasonCompanyRiskIndexFailed        Reason = "company_risk_index_failed"
	ReasonInvalidPagination             Reason = "invalid_pagination"
	ReasonCounterpartyInformationFailed Reason = "counterparty_information_failed"
	ReasonUserNotAuthenticated          Reason = "user_not_authenticated"
	ReasonReportListFailed              Reason = "report_list_failed"
	ReasonNoRetryTasks                  Reason = "no_retry_tasks"
	ReasonInvalidScheduledRunStatus     Reason = "invalid_scheduled_run_status"
	ReasonInvalidScheduledRunID         Reason = "invalid_scheduled_run_id"
	ReasonFailedScheduledRunNotFound    Reason = "failed_scheduled_run_not_found"
	ReasonCronJobRequired               Reason = "cron_job_required"
	ReasonEnabledCronJobNotFound        Reason = "enabled_cron_job_not_found"
	ReasonContractSumNegative           Reason = "contract_sum_negative"
	ReasonActualSumNegative             Reason = "actual_sum_negative"
	ReasonContractIDNegative            Reason = "contract_id_negative"
	ReasonRootContractIDNegative        Reason = "root_contract_id_negative"
	ReasonParentContractIDNegative      Reason = "parent_contract_id_negative"
	ReasonContractYearTypeIDNotPositive Reason = "contract_year_type_id_not_positive"
	ReasonCustomerBINRequired           Reason = "customer_bin_required"
	ReasonSupplierBINRequired           Reason = "supplier_bin_required"
	ReasonCreatedAtRequired             Reason = "created_at_required"
	ReasonFinancialYearNotPositive      Reason = "financial_year_not_positive"
	ReasonFinancialYearOutOfRange       Reason = "financial_year_out_of_range"
	ReasonContractStatusIDNotPositive   Reason = "contract_status_id_not_positive"
	ReasonSubjectTypeIDNotPositive      Reason = "subject_type_id_not_positive"
	ReasonContractTypeIDNotPositive     Reason = "contract_type_id_not_positive"
	ReasonInvalidRegion                 Reason = "invalid_region"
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
