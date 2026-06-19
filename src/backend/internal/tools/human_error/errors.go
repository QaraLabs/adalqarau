// Package humanerror provides errors with human-readable descriptions.
package humanerror

import (
	"fmt"
	"net/http"

	"connectrpc.com/connect"
	"github.com/pkg/errors"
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

	var humanErr *HumanError
	if errors.As(err, &humanErr) {
		return fmt.Errorf("%s: %w", operation, err)
	}

	// If not a HumanError - wrap using provided wrapper function
	if err == nil {
		return fn(errors.New(operation), msg)
	}
	return fn(fmt.Errorf("%s: %w", operation, err), msg)
}
