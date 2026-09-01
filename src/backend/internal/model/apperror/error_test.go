package apperror_test

import (
	"errors"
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
