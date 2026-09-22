package humanerror_test

import (
	"errors"
	"testing"

	humanerror "github.com/QaraLabs/adalqarau/src/backend/internal/tools/human_error"
	"google.golang.org/grpc/codes"
)

func TestHumanErrors(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		wrap func(error, string) error
		code codes.Code
	}{
		{"bad request", humanerror.BadRequest, codes.InvalidArgument},
		{"unauthorized", humanerror.Unauthorized, codes.Unauthenticated},
		{"access denied", humanerror.AccessDenied, codes.PermissionDenied},
		{"forbidden", humanerror.Forbidden, codes.PermissionDenied},
		{"not found", humanerror.NotFound, codes.NotFound},
		{"internal", humanerror.Internal, codes.Internal},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			cause := errors.New("cause")
			err := test.wrap(cause, "description")
			var humanErr *humanerror.HumanError
			if !errors.As(err, &humanErr) {
				t.Fatalf("error type = %T, want *HumanError", err)
			}
			if humanErr.GRPCStatus().Code() != test.code {
				t.Fatalf("code = %v, want %v", humanErr.GRPCStatus().Code(), test.code)
			}
			if humanErr.Description() != "description" {
				t.Fatalf("description = %q", humanErr.Description())
			}
			if !errors.Is(err, cause) {
				t.Fatal("cause was not preserved")
			}
		})
	}
}

func TestNewHumanErrorUsesDescriptionWithoutCause(t *testing.T) {
	err := humanerror.NewHumanError(nil, "description", codes.InvalidArgument)
	var humanErr *humanerror.HumanError
	if !errors.As(err, &humanErr) {
		t.Fatalf("error type = %T, want *HumanError", err)
	}
	if humanErr.Error() != "description" {
		t.Fatalf("error = %q", humanErr.Error())
	}
}
