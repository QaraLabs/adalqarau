package humanerror_test

import (
	"errors"
	"fmt"
	"testing"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/apperror"
	human_error "github.com/QaraLabs/adalqarau/src/backend/internal/tools/human_error"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc/codes"
)

func TestFromApplicationError(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name, message string
		category      apperror.Category
		reason        apperror.Reason
		code          codes.Code
	}{
		{name: "authentication", category: apperror.CategoryUnauthenticated, reason: apperror.ReasonUserNotFound, code: codes.Unauthenticated, message: "Пользователь не найден"},
		{name: "authorization", category: apperror.CategoryPermissionDenied, reason: apperror.ReasonAdminRequired, code: codes.PermissionDenied, message: "Доступ запрещен: требуются права администратора"},
		{name: "validation", category: apperror.CategoryInvalidArgument, reason: apperror.ReasonUsernameRequired, code: codes.InvalidArgument, message: "Имя пользователя обязательно"},
		{name: "missing", category: apperror.CategoryNotFound, reason: apperror.ReasonReportNotFound, code: codes.NotFound, message: "Отчет не найден"},
		{name: "internal", category: apperror.CategoryInternal, reason: apperror.ReasonReportStorageUnavailable, code: codes.Internal, message: "Хранилище отчетов не настроено"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			cause := errors.New("cause")
			ok, mapped := human_error.FromApplicationError(apperror.New(tt.category, tt.reason, cause))
			require.True(t, ok)
			var humanErr *human_error.HumanError
			require.ErrorAs(t, mapped, &humanErr)
			assert.Equal(t, tt.code, humanErr.GRPCStatus().Code())
			assert.Equal(t, tt.message, humanErr.Description())
			assert.ErrorIs(t, mapped, cause)
			var applicationErr *apperror.Error
			assert.ErrorAs(t, mapped, &applicationErr)
		})
	}
}

func TestFromApplicationErrorPreservesOperationContext(t *testing.T) {
	t.Parallel()
	cause := errors.New("database unavailable")
	err := fmt.Errorf("service operation: %w", apperror.Internal(cause, apperror.ReasonCompanySummaryFailed))

	ok, mapped := human_error.FromApplicationError(err)
	require.True(t, ok)
	assert.EqualError(t, mapped, err.Error())
	assert.ErrorIs(t, mapped, cause)
	var applicationErr *apperror.Error
	assert.ErrorAs(t, mapped, &applicationErr)
}
