package humanerror_test

import (
	"errors"
	"testing"

	human_error "github.com/QaraLabs/adalqarau/src/backend/internal/tools/human_error"
	"google.golang.org/grpc/codes"
	"google.golang.org/protobuf/types/known/wrapperspb"
)

func TestNewHumanError(t *testing.T) {
	t.Parallel()
	originalErr := errors.New("original error")
	msg := "Human readable message"

	err := human_error.NewHumanError(originalErr, msg, codes.InvalidArgument)

	var humanErr *human_error.HumanError
	if !errors.As(err, &humanErr) {
		t.Fatal("Expected HumanError type")
	}

	if humanErr.Error() != originalErr.Error() {
		t.Errorf("Expected error message '%s', got '%s'", originalErr.Error(), humanErr.Error())
	}

	if humanErr.Description() != msg {
		t.Errorf("Expected description '%s', got '%s'", msg, humanErr.Description())
	}

	if humanErr.GRPCStatus().Code() != codes.InvalidArgument {
		t.Errorf("Expected code %v, got %v", codes.InvalidArgument, humanErr.GRPCStatus().Code())
	}
}

func TestNewHumanErrorWithNilError(t *testing.T) {
	t.Parallel()
	msg := "Human readable message"

	err := human_error.NewHumanError(nil, msg, codes.InvalidArgument)

	var humanErr *human_error.HumanError
	if !errors.As(err, &humanErr) {
		t.Fatal("Expected HumanError type")
	}

	if humanErr.Error() != msg {
		t.Errorf("Expected error message '%s', got '%s'", msg, humanErr.Error())
	}

	if humanErr.Description() != msg {
		t.Errorf("Expected description '%s', got '%s'", msg, humanErr.Description())
	}
}

func TestBadRequest(t *testing.T) {
	t.Parallel()
	originalErr := errors.New("validation failed")
	msg := "Неверные данные"

	err := human_error.BadRequest(originalErr, msg)

	var humanErr *human_error.HumanError
	if !errors.As(err, &humanErr) {
		t.Fatal("Expected HumanError type")
	}

	if humanErr.GRPCStatus().Code() != codes.InvalidArgument {
		t.Errorf("Expected code %v, got %v", codes.InvalidArgument, humanErr.GRPCStatus().Code())
	}
}

func TestUnauthorized(t *testing.T) {
	t.Parallel()
	originalErr := errors.New("invalid credentials")
	msg := "Неверное имя пользователя или пароль"

	err := human_error.Unauthorized(originalErr, msg)

	var humanErr *human_error.HumanError
	if !errors.As(err, &humanErr) {
		t.Fatal("Expected HumanError type")
	}

	if humanErr.GRPCStatus().Code() != codes.Unauthenticated {
		t.Errorf("Expected code %v, got %v", codes.Unauthenticated, humanErr.GRPCStatus().Code())
	}
}

func TestAccessDenied(t *testing.T) {
	t.Parallel()
	originalErr := errors.New("insufficient permissions")
	msg := "Недостаточно прав"

	err := human_error.AccessDenied(originalErr, msg)

	var humanErr *human_error.HumanError
	if !errors.As(err, &humanErr) {
		t.Fatal("Expected HumanError type")
	}

	if humanErr.GRPCStatus().Code() != codes.PermissionDenied {
		t.Errorf("Expected code %v, got %v", codes.PermissionDenied, humanErr.GRPCStatus().Code())
	}
}

func TestNotFound(t *testing.T) {
	t.Parallel()
	originalErr := errors.New("user not found")
	msg := "Пользователь не найден"

	err := human_error.NotFound(originalErr, msg)

	var humanErr *human_error.HumanError
	if !errors.As(err, &humanErr) {
		t.Fatal("Expected HumanError type")
	}

	if humanErr.GRPCStatus().Code() != codes.NotFound {
		t.Errorf("Expected code %v, got %v", codes.NotFound, humanErr.GRPCStatus().Code())
	}
}

func TestInternal(t *testing.T) {
	t.Parallel()
	originalErr := errors.New("database connection failed")
	msg := "Внутренняя ошибка сервера"

	err := human_error.Internal(originalErr, msg)

	var humanErr *human_error.HumanError
	if !errors.As(err, &humanErr) {
		t.Fatal("Expected HumanError type")
	}

	if humanErr.GRPCStatus().Code() != codes.Internal {
		t.Errorf("Expected code %v, got %v", codes.Internal, humanErr.GRPCStatus().Code())
	}
}

func TestGRPCStatusDetails(t *testing.T) {
	t.Parallel()
	originalErr := errors.New("test error")
	msg := "Тестовое сообщение"

	err := human_error.NewHumanError(originalErr, msg, codes.InvalidArgument)

	var humanErr *human_error.HumanError
	if !errors.As(err, &humanErr) {
		t.Fatal("Expected HumanError type")
	}

	details := humanErr.GRPCStatus().Details()
	if len(details) != 1 {
		t.Fatalf("Expected 1 detail, got %d", len(details))
	}

	stringValue, ok := details[0].(*wrapperspb.StringValue)
	if !ok {
		t.Fatal("Expected StringValue detail")
	}

	if stringValue.GetValue() != msg {
		t.Errorf("Expected detail value '%s', got '%s'", msg, stringValue.GetValue())
	}
}

// Tests for HTTP status functions compatible with gRPC Gateway.
func TestConflict(t *testing.T) {
	t.Parallel()
	originalErr := errors.New("resource already exists")
	msg := "Ресурс уже существует"

	err := human_error.Conflict(originalErr, msg)

	var humanErr *human_error.HumanError
	if !errors.As(err, &humanErr) {
		t.Fatal("Expected HumanError type")
	}

	if humanErr.GRPCStatus().Code() != codes.AlreadyExists {
		t.Errorf("Expected code %v, got %v", codes.AlreadyExists, humanErr.GRPCStatus().Code())
	}
}

func TestTooManyRequests(t *testing.T) {
	t.Parallel()
	originalErr := errors.New("rate limit exceeded")
	msg := "Превышен лимит запросов"

	err := human_error.TooManyRequests(originalErr, msg)

	var humanErr *human_error.HumanError
	if !errors.As(err, &humanErr) {
		t.Fatal("Expected HumanError type")
	}

	if humanErr.GRPCStatus().Code() != codes.ResourceExhausted {
		t.Errorf("Expected code %v, got %v", codes.ResourceExhausted, humanErr.GRPCStatus().Code())
	}
}

func TestServiceUnavailable(t *testing.T) {
	t.Parallel()
	originalErr := errors.New("service temporarily unavailable")
	msg := "Сервис временно недоступен"

	err := human_error.ServiceUnavailable(originalErr, msg)

	var humanErr *human_error.HumanError
	if !errors.As(err, &humanErr) {
		t.Fatal("Expected HumanError type")
	}

	if humanErr.GRPCStatus().Code() != codes.Unavailable {
		t.Errorf("Expected code %v, got %v", codes.Unavailable, humanErr.GRPCStatus().Code())
	}
}

func TestCancelled(t *testing.T) {
	t.Parallel()
	originalErr := errors.New("operation cancelled")
	msg := "Операция отменена"

	err := human_error.Cancelled(originalErr, msg)

	var humanErr *human_error.HumanError
	if !errors.As(err, &humanErr) {
		t.Fatal("Expected HumanError type")
	}

	if humanErr.GRPCStatus().Code() != codes.Canceled {
		t.Errorf("Expected code %v, got %v", codes.Canceled, humanErr.GRPCStatus().Code())
	}
}

func TestUnknown(t *testing.T) {
	t.Parallel()
	originalErr := errors.New("unknown error")
	msg := "Неизвестная ошибка"

	err := human_error.Unknown(originalErr, msg)

	var humanErr *human_error.HumanError
	if !errors.As(err, &humanErr) {
		t.Fatal("Expected HumanError type")
	}

	if humanErr.GRPCStatus().Code() != codes.Unknown {
		t.Errorf("Expected code %v, got %v", codes.Unknown, humanErr.GRPCStatus().Code())
	}
}

func TestDeadlineExceeded(t *testing.T) {
	t.Parallel()
	originalErr := errors.New("operation timeout")
	msg := "Превышено время ожидания"

	err := human_error.DeadlineExceeded(originalErr, msg)

	var humanErr *human_error.HumanError
	if !errors.As(err, &humanErr) {
		t.Fatal("Expected HumanError type")
	}

	if humanErr.GRPCStatus().Code() != codes.DeadlineExceeded {
		t.Errorf("Expected code %v, got %v", codes.DeadlineExceeded, humanErr.GRPCStatus().Code())
	}
}

func TestResourceExhausted(t *testing.T) {
	t.Parallel()
	originalErr := errors.New("resource exhausted")
	msg := "Ресурсы исчерпаны"

	err := human_error.ResourceExhausted(originalErr, msg)

	var humanErr *human_error.HumanError
	if !errors.As(err, &humanErr) {
		t.Fatal("Expected HumanError type")
	}

	if humanErr.GRPCStatus().Code() != codes.ResourceExhausted {
		t.Errorf("Expected code %v, got %v", codes.ResourceExhausted, humanErr.GRPCStatus().Code())
	}
}

func TestFailedPrecondition(t *testing.T) {
	t.Parallel()
	originalErr := errors.New("precondition failed")
	msg := "Предусловие не выполнено"

	err := human_error.FailedPrecondition(originalErr, msg)

	var humanErr *human_error.HumanError
	if !errors.As(err, &humanErr) {
		t.Fatal("Expected HumanError type")
	}

	if humanErr.GRPCStatus().Code() != codes.FailedPrecondition {
		t.Errorf("Expected code %v, got %v", codes.FailedPrecondition, humanErr.GRPCStatus().Code())
	}
}

func TestAborted(t *testing.T) {
	t.Parallel()
	originalErr := errors.New("operation aborted")
	msg := "Операция прервана"

	err := human_error.Aborted(originalErr, msg)

	var humanErr *human_error.HumanError
	if !errors.As(err, &humanErr) {
		t.Fatal("Expected HumanError type")
	}

	if humanErr.GRPCStatus().Code() != codes.Aborted {
		t.Errorf("Expected code %v, got %v", codes.Aborted, humanErr.GRPCStatus().Code())
	}
}

func TestOutOfRange(t *testing.T) {
	t.Parallel()
	originalErr := errors.New("out of range")
	msg := "Выход за границы"

	err := human_error.OutOfRange(originalErr, msg)

	var humanErr *human_error.HumanError
	if !errors.As(err, &humanErr) {
		t.Fatal("Expected HumanError type")
	}

	if humanErr.GRPCStatus().Code() != codes.OutOfRange {
		t.Errorf("Expected code %v, got %v", codes.OutOfRange, humanErr.GRPCStatus().Code())
	}
}

func TestUnimplemented(t *testing.T) {
	t.Parallel()
	originalErr := errors.New("feature not implemented")
	msg := "Функция не реализована"

	err := human_error.Unimplemented(originalErr, msg)

	var humanErr *human_error.HumanError
	if !errors.As(err, &humanErr) {
		t.Fatal("Expected HumanError type")
	}

	if humanErr.GRPCStatus().Code() != codes.Unimplemented {
		t.Errorf("Expected code %v, got %v", codes.Unimplemented, humanErr.GRPCStatus().Code())
	}
}

func TestUnavailable(t *testing.T) {
	t.Parallel()
	originalErr := errors.New("service unavailable")
	msg := "Сервис недоступен"

	err := human_error.Unavailable(originalErr, msg)

	var humanErr *human_error.HumanError
	if !errors.As(err, &humanErr) {
		t.Fatal("Expected HumanError type")
	}

	if humanErr.GRPCStatus().Code() != codes.Unavailable {
		t.Errorf("Expected code %v, got %v", codes.Unavailable, humanErr.GRPCStatus().Code())
	}
}

func TestDataLoss(t *testing.T) {
	t.Parallel()
	originalErr := errors.New("data corruption detected")
	msg := "Потеря данных"

	err := human_error.DataLoss(originalErr, msg)

	var humanErr *human_error.HumanError
	if !errors.As(err, &humanErr) {
		t.Fatal("Expected HumanError type")
	}

	if humanErr.GRPCStatus().Code() != codes.DataLoss {
		t.Errorf("Expected code %v, got %v", codes.DataLoss, humanErr.GRPCStatus().Code())
	}
}
