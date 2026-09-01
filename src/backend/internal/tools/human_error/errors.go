// Package humanerror provides errors with human-readable descriptions.
package humanerror

import (
	"errors"
	"fmt"
	"net/http"
	"time"

	"connectrpc.com/connect"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/apperror"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/wrapperspb"
)

const (
	MsgAccessDeniedAuthenticationRequired = "Доступ запрещен: требуется аутентификация"
	MsgAccessDeniedAdminRequired          = "Доступ запрещен: требуются права администратора"
	MsgAccessDeniedAdminRightsRequired    = "Доступ запрещен: требуется администраторские права"
	MsgAccessDeniedOwnPasswordOnly        = "Доступ запрещен: можно изменить только собственный пароль или требуется администраторские права"
	MsgInvalidAuthFormat                  = "Неверный формат авторизации"
	MsgInvalidAuthToken                   = "Неверный токен авторизации"
	MsgInvalidAuthTokenClaims             = "Неверные данные в токене авторизации"
	MsgInvalidAuthTokenExpiration         = "Неверный срок действия токена"
	MsgInvalidAuthTokenFormat             = "Неверный формат токена авторизации"
	MsgInvalidOrExpiredToken              = "Неверный или истекший токен"
	MsgInvalidRefreshToken                = "Неверный токен обновления"
	MsgMissingAuthorization               = "Отсутствует авторизация"
	MsgMissingAuthToken                   = "Отсутствует токен авторизации"
	MsgRequestCanceled                    = "Запрос отменён"
	MsgUserNotFound                       = "Пользователь не найден"
	MsgUsernameRequired                   = "Имя пользователя обязательно"
	MsgUnexpectedError                    = "Произошла непредвиденная ошибка"
	MsgViewerWriteDenied                  = "У вас нет прав на выполнение этой операции"
)

// HumanError представляет ошибку с человекочитаемым описанием и gRPC статусом.
type HumanError struct {
	err    error          // Оригинальная ошибка
	status *status.Status // gRPC статус ошибки
	desc   string         // Человекочитаемое описание для пользователя
}

// Error возвращает текст оригинальной ошибки для логирования.
func (e *HumanError) Error() string {
	return e.err.Error()
}

func (e *HumanError) Unwrap() error { return e.err }

// GRPCStatus возвращает gRPC статус ошибки для использования в gRPC сервисах.
func (e *HumanError) GRPCStatus() *status.Status {
	return e.status
}

// Description возвращает человекочитаемое описание ошибки для отображения пользователю.
func (e *HumanError) Description() string {
	return e.desc
}

// ConnectCode возвращает Connect код ошибки.
func (e *HumanError) ConnectCode() connect.Code {
	return grpcCodeToConnectCode(e.status.Code())
}

// grpcCodeToConnectCode converts gRPC code to Connect code.
func grpcCodeToConnectCode(code codes.Code) connect.Code {
	switch code {
	case codes.OK:
		return 0 // No error
	case codes.Canceled:
		return connect.CodeCanceled
	case codes.Unknown:
		return connect.CodeUnknown
	case codes.InvalidArgument:
		return connect.CodeInvalidArgument
	case codes.DeadlineExceeded:
		return connect.CodeDeadlineExceeded
	case codes.NotFound:
		return connect.CodeNotFound
	case codes.AlreadyExists:
		return connect.CodeAlreadyExists
	case codes.PermissionDenied:
		return connect.CodePermissionDenied
	case codes.ResourceExhausted:
		return connect.CodeResourceExhausted
	case codes.FailedPrecondition:
		return connect.CodeFailedPrecondition
	case codes.Aborted:
		return connect.CodeAborted
	case codes.OutOfRange:
		return connect.CodeOutOfRange
	case codes.Unimplemented:
		return connect.CodeUnimplemented
	case codes.Internal:
		return connect.CodeInternal
	case codes.Unavailable:
		return connect.CodeUnavailable
	case codes.DataLoss:
		return connect.CodeDataLoss
	case codes.Unauthenticated:
		return connect.CodeUnauthenticated
	default:
		return connect.CodeUnknown
	}
}

// Unauthorized создает ошибку аутентификации (401 Unauthorized).
// Используется когда пользователь не предоставил корректные учетные данные.
func Unauthorized(err error, msg string) error {
	const op = "human_error.Unauthorized"

	return NewHumanError(wrapOperation(op, err), msg, codes.Unauthenticated)
}

// AccessDenied создает ошибку авторизации (403 Forbidden).
// Используется когда пользователь аутентифицирован, но не имеет прав доступа.
func AccessDenied(err error, msg string) error {
	const op = "human_error.AccessDenied"

	return NewHumanError(wrapOperation(op, err), msg, codes.PermissionDenied)
}

// Forbidden создает ошибку запрета доступа (403 Forbidden).
// Алиас для AccessDenied для совместимости с HTTP терминологией.
func Forbidden(err error, msg string) error {
	const op = "human_error.Forbidden"

	return NewHumanError(wrapOperation(op, err), msg, codes.PermissionDenied)
}

// NotFound создает ошибку "ресурс не найден" (404 Not Found).
// Используется когда запрашиваемый ресурс не существует.
func NotFound(err error, msg string) error {
	const op = "human_error.NotFound"

	return NewHumanError(wrapOperation(op, err), msg, codes.NotFound)
}

// BadRequest создает ошибку неверного запроса (400 Bad Request).
// Используется для ошибок валидации входных данных.
func BadRequest(err error, msg string) error {
	const op = "human_error.BadRequest"

	return NewHumanError(wrapOperation(op, err), msg, codes.InvalidArgument)
}

// AlreadyExists создает ошибку "уже существует" (409 Already Exists).
// Используется когда пытаемся создать ресурс, который уже существует.
func AlreadyExists(err error, msg string) error {
	const op = "human_error.AlreadyExists"

	return NewHumanError(wrapOperation(op, err), msg, codes.AlreadyExists)
}

// Internal создает ошибку внутреннего сервера (500 Internal Server Error).
// Используется для непредвиденных ошибок сервера.
func Internal(err error, msg string) error {
	const op = "human_error.Internal"

	return NewHumanError(wrapOperation(op, err), msg, codes.Internal)
}

// ===============================================
// Additional HTTP status functions for gRPC Gateway compatibility
// ===============================================

// Conflict создает ошибку конфликта (409 Conflict).
// Используется когда запрос конфликтует с текущим состоянием ресурса.
func Conflict(err error, msg string) error {
	const op = "human_error.Conflict"

	return NewHumanError(wrapOperation(op, err), msg, codes.AlreadyExists)
}

// TooManyRequests создает ошибку превышения лимита запросов (429 Too Many Requests).
// Используется когда клиент отправил слишком много запросов.
func TooManyRequests(err error, msg string) error {
	const op = "human_error.TooManyRequests"

	return NewHumanError(wrapOperation(op, err), msg, codes.ResourceExhausted)
}

// ServiceUnavailable создает ошибку недоступности сервиса (503 Service Unavailable).
// Используется когда сервер временно недоступен.
func ServiceUnavailable(err error, msg string) error {
	const op = "human_error.ServiceUnavailable"

	return NewHumanError(wrapOperation(op, err), msg, codes.Unavailable)
}

// ===============================================
// Core gRPC error functions that map well to HTTP
// ===============================================

// Cancelled создает ошибку отмененной операции.
// Используется когда операция была отменена клиентом.
func Cancelled(err error, msg string) error {
	const op = "human_error.Cancelled"

	return NewHumanError(wrapOperation(op, err), msg, codes.Canceled)
}

// Unknown создает ошибку неизвестного типа.
// Используется когда тип ошибки не может быть определен.
func Unknown(err error, msg string) error {
	const op = "human_error.Unknown"

	return NewHumanError(wrapOperation(op, err), msg, codes.Unknown)
}

// DeadlineExceeded создает ошибку превышения срока выполнения.
// Используется когда операция не завершилась в отведенное время.
func DeadlineExceeded(err error, msg string) error {
	const op = "human_error.DeadlineExceeded"

	return NewHumanError(wrapOperation(op, err), msg, codes.DeadlineExceeded)
}

// ResourceExhausted создает ошибку исчерпания ресурсов.
// Используется когда какой-либо ресурс исчерпан (квота, лимиты и т.д.).
func ResourceExhausted(err error, msg string) error {
	const op = "human_error.ResourceExhausted"

	return NewHumanError(wrapOperation(op, err), msg, codes.ResourceExhausted)
}

// FailedPrecondition создает ошибку невыполненного предусловия.
// Используется когда система не в состоянии для выполнения операции.
func FailedPrecondition(err error, msg string) error {
	const op = "human_error.FailedPrecondition"

	return NewHumanError(wrapOperation(op, err), msg, codes.FailedPrecondition)
}

// Aborted создает ошибку прерванной операции.
// Используется когда операция была прервана из-за конкурентной модификации.
func Aborted(err error, msg string) error {
	const op = "human_error.Aborted"

	return NewHumanError(wrapOperation(op, err), msg, codes.Aborted)
}

// OutOfRange создает ошибку выхода за допустимые границы.
// Используется когда операция выходит за допустимый диапазон.
func OutOfRange(err error, msg string) error {
	const op = "human_error.OutOfRange"

	return NewHumanError(wrapOperation(op, err), msg, codes.OutOfRange)
}

// Unimplemented создает ошибку нереализованной функциональности.
// Используется когда операция не реализована или не поддерживается.
func Unimplemented(err error, msg string) error {
	const op = "human_error.Unimplemented"

	return NewHumanError(wrapOperation(op, err), msg, codes.Unimplemented)
}

// Unavailable создает ошибку недоступности сервиса.
// Используется когда сервис временно недоступен.
func Unavailable(err error, msg string) error {
	const op = "human_error.Unavailable"

	return NewHumanError(wrapOperation(op, err), msg, codes.Unavailable)
}

// DataLoss создает ошибку потери данных.
// Используется когда произошла необратимая потеря или повреждение данных.
func DataLoss(err error, msg string) error {
	const op = "human_error.DataLoss"

	return NewHumanError(wrapOperation(op, err), msg, codes.DataLoss)
}

// NewHumanError wrapper.
func NewHumanError(err error, msg string, code codes.Code) error {
	const op = "human_error.NewHumanError"

	if msg == "" {
		msg = op
	}

	var errMsg string
	if err == nil {
		errMsg = msg
		err = errors.New(errMsg)
	} else {
		errMsg = err.Error()
	}
	st := status.New(code, errMsg)
	st, _ = st.WithDetails(&wrapperspb.StringValue{Value: msg})

	return &HumanError{
		err:    err,
		status: st,
		desc:   msg,
	}
}

// SetHTTPError writes error response to w.
func SetHTTPError(w http.ResponseWriter, err error) {
	setHTTPError(w, err)
}

// WrapperFunc represents a function that creates a HumanError.
type WrapperFunc func(error, string) error

func wrapOperation(op string, err error) error {
	if err == nil {
		return nil
	}
	return fmt.Errorf("%s: %w", op, err)
}

// GetHumanErrorOrWrap checks if err is already a HumanError, if yes - wraps it with operation name,
// if no - wraps it using the provided wrapper function.
func GetHumanErrorOrWrap(operation string, err error, msg string, fn WrapperFunc) error {
	const op = "human_error.GetHumanErrorOrWrap"

	if operation == "" {
		operation = op
	}

	if _, ok := errors.AsType[*HumanError](err); ok {
		return fmt.Errorf("%s: %w", operation, err)
	}
	if ok, mapped := FromApplicationError(err); ok {
		return fmt.Errorf("%s: %w", operation, mapped)
	}

	// If not a HumanError - wrap using provided wrapper function
	if err == nil {
		return fn(errors.New(operation), msg)
	}
	return fn(fmt.Errorf("%s: %w", operation, err), msg)
}

// FromApplicationError maps a transport-neutral application failure to the
// existing public RPC contract at the presentation boundary.
func FromApplicationError(err error) (bool, error) {
	var applicationError *apperror.Error
	if !errors.As(err, &applicationError) {
		return false, nil
	}
	code := applicationCategoryCode(applicationError.Category())
	message := applicationReasonMessage(applicationError)
	mapped := NewHumanError(applicationError.Cause(), message, code)
	if humanError, ok := errors.AsType[*HumanError](mapped); ok {
		// Keep the complete application error chain for logging and errors.Is/As,
		// while NewHumanError retains the legacy RPC status and user description.
		humanError.err = err
	}
	return true, mapped
}

func applicationCategoryCode(category apperror.Category) codes.Code {
	switch category {
	case apperror.CategoryUnauthenticated:
		return codes.Unauthenticated
	case apperror.CategoryPermissionDenied:
		return codes.PermissionDenied
	case apperror.CategoryNotFound:
		return codes.NotFound
	case apperror.CategoryInvalidArgument:
		return codes.InvalidArgument
	case apperror.CategoryAlreadyExists:
		return codes.AlreadyExists
	default:
		return codes.Internal
	}
}

func applicationReasonMessage(err *apperror.Error) string {
	switch err.Reason() {
	case apperror.ReasonAuthenticationRequired:
		return MsgAccessDeniedAuthenticationRequired
	case apperror.ReasonAdminRequired:
		return MsgAccessDeniedAdminRequired
	case apperror.ReasonAdminRightsRequired:
		return MsgAccessDeniedAdminRightsRequired
	case apperror.ReasonUsernameRequired:
		return MsgUsernameRequired
	case apperror.ReasonUserNotFound:
		return MsgUserNotFound
	case apperror.ReasonSelfDeletionForbidden:
		return "Нельзя удалить собственный аккаунт"
	case apperror.ReasonNewNameRequired:
		return "Новое имя обязательно"
	case apperror.ReasonInvalidUserRegions:
		if err.Cause() != nil {
			return fmt.Sprintf("Неверные регионы: %v", err.Cause())
		}
		return "Неверные регионы"
	case apperror.ReasonUnknownIndicator:
		return "Неизвестный индикатор"
	case apperror.ReasonInvalidIndicator:
		return "Недопустимый индикатор"
	case apperror.ReasonIndicatorUnavailable:
		return "Индикатор отключен или недоступен для вашей роли"
	case apperror.ReasonAnomalyNotFound:
		return "Аномалия не найдена"
	case apperror.ReasonInvalidReportID:
		return "Некорректный идентификатор отчета"
	case apperror.ReasonReportNotFound:
		return "Отчет не найден"
	case apperror.ReasonInvalidUnloadID:
		return "Некорректный идентификатор выгрузки"
	case apperror.ReasonUnloadNotFound:
		return "Выгрузка не найдена"
	case apperror.ReasonReportStorageUnavailable:
		return "Хранилище отчетов не настроено"
	case apperror.ReasonCompanyBINRequired:
		return "БИН компании не может быть пустым"
	case apperror.ReasonReportYearRequired:
		return "Необходимо указать год"
	case apperror.ReasonReportIndicatorsUnavailable:
		return "Запрошенные индикаторы недоступны для вашей роли"
	case apperror.ReasonReportRendererUnavailable:
		return "Генератор отчетов не настроен"
	case apperror.ReasonReportRenderingFailed:
		return "Не удалось сформировать DOCX-отчет"
	case apperror.ReasonReportStorageFailed:
		return "Не удалось сохранить DOCX-отчет"
	case apperror.ReasonReportLinkFailed:
		return "Не удалось получить ссылку на DOCX-отчет"
	case apperror.ReasonCachedReportLinkFailed:
		return "Не удалось получить ссылку на кэшированный DOCX-отчет"
	case apperror.ReasonCompanyInformationFailed:
		return "Не удалось получить информацию о компании"
	case apperror.ReasonCompanyAppearancesFailed:
		return "Не удалось получить появления компании в индикаторах"
	case apperror.ReasonCompanySummaryFailed:
		return "Не удалось получить сводку по компании"
	case apperror.ReasonCompanyRiskIndexFailed:
		return "Не удалось получить индекс риска компании"
	case apperror.ReasonInvalidPagination:
		return "Некорректные параметры пагинации"
	case apperror.ReasonCounterpartyInformationFailed:
		return "Не удалось получить информацию о контрагентах"
	case apperror.ReasonUserNotAuthenticated:
		return "Пользователь не авторизован"
	case apperror.ReasonReportListFailed:
		return "Не удалось получить список отчетов"
	case apperror.ReasonNoRetryTasks:
		return "Не указаны задачи для повтора"
	case apperror.ReasonInvalidScheduledRunStatus:
		return "Некорректный статус задания"
	case apperror.ReasonInvalidScheduledRunID:
		return "Некорректный идентификатор задания"
	case apperror.ReasonFailedScheduledRunNotFound:
		return "Завершённое с ошибкой задание не найдено"
	case apperror.ReasonCronJobRequired:
		return "Не указано cron-задание"
	case apperror.ReasonEnabledCronJobNotFound:
		return "Включённое cron-задание не найдено"
	case apperror.ReasonContractSumNegative:
		return "сумма договора не может быть отрицательной"
	case apperror.ReasonActualSumNegative:
		return "фактическая сумма не может быть отрицательной"
	case apperror.ReasonContractIDNegative:
		return "ID договора не может быть отрицательным"
	case apperror.ReasonRootContractIDNegative:
		return "ID корневого договора не может быть отрицательным"
	case apperror.ReasonParentContractIDNegative:
		return "ID родительского договора не может быть отрицательным"
	case apperror.ReasonContractYearTypeIDNotPositive:
		return "ID типа года договора должен быть положительным"
	case apperror.ReasonCustomerBINRequired:
		return "БИН заказчика не может быть пустым"
	case apperror.ReasonSupplierBINRequired:
		return "БИН поставщика не может быть пустым"
	case apperror.ReasonCreatedAtRequired:
		return "дата создания не может быть пустой"
	case apperror.ReasonFinancialYearNotPositive:
		return "финансовый год должен быть положительным"
	case apperror.ReasonFinancialYearOutOfRange:
		return fmt.Sprintf("финансовый год должен быть между 2016 и %d", time.Now().Year())
	case apperror.ReasonContractStatusIDNotPositive:
		return "ID статуса договора должен быть положительным"
	case apperror.ReasonSubjectTypeIDNotPositive:
		return "ID типа предмета должен быть положительным"
	case apperror.ReasonContractTypeIDNotPositive:
		return "ID типа договора должен быть положительным"
	case apperror.ReasonInvalidRegion:
		return "недопустимое значение региона"
	default:
		return MsgUnexpectedError
	}
}
