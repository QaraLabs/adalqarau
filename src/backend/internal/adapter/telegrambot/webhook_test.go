package telegrambot

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/telegram"
)

func TestWebhookHandler(t *testing.T) {
	t.Parallel()

	const secret = "test_secret"
	tests := []struct {
		name       string
		method     string
		secret     string
		body       string
		wantStatus int
		wantCalls  int
	}{
		{name: "valid update", method: http.MethodPost, secret: secret, body: `{"update_id":1}`, wantStatus: http.StatusNoContent, wantCalls: 1},
		{name: "wrong method", method: http.MethodGet, secret: secret, body: `{}`, wantStatus: http.StatusMethodNotAllowed},
		{name: "wrong secret", method: http.MethodPost, secret: "wrong", body: `{}`, wantStatus: http.StatusUnauthorized},
		{name: "invalid JSON", method: http.MethodPost, secret: secret, body: `{`, wantStatus: http.StatusBadRequest},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			handler := &updateHandlerFake{}
			req := httptest.NewRequest(tt.method, "/telegram/webhook", strings.NewReader(tt.body))
			req.Header.Set(secretHeader, tt.secret)
			response := httptest.NewRecorder()

			NewWebhookHandler(secret, handler).ServeHTTP(response, req)

			if response.Code != tt.wantStatus || handler.calls != tt.wantCalls {
				t.Fatalf("status = %d, calls = %d", response.Code, handler.calls)
			}
		})
	}
}

type updateHandlerFake struct {
	calls int
}

func (f *updateHandlerFake) HandleUpdate(context.Context, telegram.Update) {
	f.calls++
}
