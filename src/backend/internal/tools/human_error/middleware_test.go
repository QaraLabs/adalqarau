package humanerror_test

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	human_error "github.com/QaraLabs/adalqarau/src/backend/internal/tools/human_error"
	"github.com/stretchr/testify/assert"
)

func TestErrHandler(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name           string
		err            error
		expectedStatus int
	}{
		{
			name:           "bad request error",
			err:            human_error.BadRequest(errors.New("bad input"), "Некорректный запрос"),
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:           "not found error",
			err:            human_error.NotFound(errors.New("not found"), "Не найдено"),
			expectedStatus: http.StatusNotFound,
		},
		{
			name:           "internal error",
			err:            human_error.Internal(errors.New("internal"), "Внутренняя ошибка"),
			expectedStatus: http.StatusInternalServerError,
		},
		{
			name:           "unauthorized error",
			err:            human_error.Unauthorized(errors.New("unauthorized"), "Не авторизован"),
			expectedStatus: http.StatusUnauthorized,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			rec := httptest.NewRecorder()
			req := httptest.NewRequest(http.MethodGet, "/test", nil)

			human_error.ErrHandler(req.Context(), nil, nil, rec, req, tc.err)

			assert.Equal(t, tc.expectedStatus, rec.Code)
			assert.Equal(t, "application/json", rec.Header().Get("Content-Type"))
		})
	}
}

func TestErrHandler_NonHumanError(t *testing.T) {
	t.Parallel()

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/test", nil)

	standardErr := errors.New("standard error")

	human_error.ErrHandler(req.Context(), nil, nil, rec, req, standardErr)

	// Non-human errors get converted to Unknown status (code 2)
	assert.Equal(t, "application/json", rec.Header().Get("Content-Type"))
}

func TestSetHTTPError(t *testing.T) {
	t.Parallel()

	rec := httptest.NewRecorder()
	err := human_error.BadRequest(errors.New("test"), "Test error")

	human_error.SetHTTPError(rec, err)

	assert.Equal(t, http.StatusBadRequest, rec.Code)
	assert.Equal(t, "application/json", rec.Header().Get("Content-Type"))
}

func TestSetHTTPError_ResponseContainsJSON(t *testing.T) {
	t.Parallel()

	rec := httptest.NewRecorder()
	err := human_error.NotFound(errors.New("not found"), "Элемент не найден")

	human_error.SetHTTPError(rec, err)

	assert.Contains(t, rec.Body.String(), "error")
	assert.Contains(t, rec.Body.String(), "data")
}
