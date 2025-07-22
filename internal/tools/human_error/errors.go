// Package human_error предоставляет API ошибки с человекочитаемыми описаниями.
package human_error

import (
	"fmt"
	"net/http"

	"github.com/pkg/errors"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/wrapperspb"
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

// Unauthorized создает ошибку аутентификации (401 Unauthorized).
// Используется когда пользователь не предоставил корректные учетные данные.
func Unauthorized(err error, msg string) error {
	return NewHumanError(err, msg, codes.Unauthenticated)
}

// AccessDenied создает ошибку авторизации (403 Forbidden).
// Используется когда пользователь аутентифицирован, но не имеет прав доступа.
func AccessDenied(err error, msg string) error {
	return NewHumanError(err, msg, codes.PermissionDenied)
}

// NotFound создает ошибку "ресурс не найден" (404 Not Found).
// Используется когда запрашиваемый ресурс не существует.
func NotFound(err error, msg string) error {
	return NewHumanError(err, msg, codes.NotFound)
}

// BadRequest создает ошибку неверного запроса (400 Bad Request).
// Используется для ошибок валидации входных данных.
func BadRequest(err error, msg string) error {
	return NewHumanError(err, msg, codes.InvalidArgument)
}

// AlreadyExists создает ошибку "уже существует" (409 Already Exists).
// Используется когда пытаемся создать ресурс, который уже существует.
func AlreadyExists(err error, msg string) error {
	return NewHumanError(err, msg, codes.AlreadyExists)
}

// Internal создает ошибку внутреннего сервера (500 Internal Server Error).
// Используется для непредвиденных ошибок сервера.
func Internal(err error, msg string) error {
	return NewHumanError(err, msg, codes.Internal)
}

// NewHumanError wrapper.
func NewHumanError(err error, msg string, code codes.Code) error {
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

// GetHumanErrorOrWrap checks if err is already a HumanError, if yes - wraps it with operation name,
// if no - wraps it using the provided wrapper function.
func GetHumanErrorOrWrap(op string, err error, msg string, fn WrapperFunc) error {
	var humanErr *HumanError
	if errors.As(err, &humanErr) {
		return fmt.Errorf("%s: %w", op, err)
	}

	// If not a HumanError - wrap using provided wrapper function
	if err == nil {
		return fn(errors.New(op), msg)
	}
	return fn(fmt.Errorf("%s: %w", op, err), msg)
}
