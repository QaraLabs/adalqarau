package apperror_test

import (
	"errors"
	"fmt"
	"testing"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/apperror"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestErrorPreservesCategoryReasonAndCause(t *testing.T) {
	t.Parallel()
	cause := errors.New("database unavailable")
	err := apperror.Internal(cause, apperror.ReasonReportStorageUnavailable)

	var applicationError *apperror.Error
	require.ErrorAs(t, err, &applicationError)
	assert.Equal(t, apperror.CategoryInternal, applicationError.Category())
	assert.Equal(t, apperror.ReasonReportStorageUnavailable, applicationError.Reason())
	assert.ErrorIs(t, err, cause)
	assert.Equal(t, cause.Error(), err.Error())
}

func TestWrap(t *testing.T) {
	t.Parallel()

	cause := errors.New("database unavailable")
	tests := []struct {
		name         string
		err          error
		wantCategory apperror.Category
		wantReason   apperror.Reason
		wantText     string
	}{
		{
			name:         "other error takes the fallback",
			err:          cause,
			wantCategory: apperror.CategoryInvalidArgument,
			wantReason:   apperror.ReasonInvalidRequest,
			wantText:     "database unavailable",
		},
		{
			name:         "nil takes the fallback",
			wantCategory: apperror.CategoryInvalidArgument,
			wantReason:   apperror.ReasonInvalidRequest,
			wantText:     "application error: invalid_argument: invalid_request",
		},
		{
			name:         "application error keeps its category and reason",
			err:          apperror.NotFound(cause, apperror.ReasonReportNotFound),
			wantCategory: apperror.CategoryNotFound,
			wantReason:   apperror.ReasonReportNotFound,
			wantText:     "database unavailable",
		},
		{
			name:         "wrapped application error keeps its category and reason",
			err:          fmt.Errorf("inner: %w", apperror.NotFound(cause, apperror.ReasonReportNotFound)),
			wantCategory: apperror.CategoryNotFound,
			wantReason:   apperror.ReasonReportNotFound,
			wantText:     "inner: database unavailable",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			err := apperror.Wrap(tt.err, apperror.ReasonInvalidRequest, apperror.BadRequest)

			var applicationError *apperror.Error
			require.ErrorAs(t, err, &applicationError)
			assert.Equal(t, tt.wantCategory, applicationError.Category())
			assert.Equal(t, tt.wantReason, applicationError.Reason())
			assert.Equal(t, tt.wantText, err.Error())
		})
	}
}
