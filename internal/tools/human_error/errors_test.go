package human_error_test

import (
	"errors"
	"testing"

	"github.com/DACA-Project/daca-api/internal/tools/human_error"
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
