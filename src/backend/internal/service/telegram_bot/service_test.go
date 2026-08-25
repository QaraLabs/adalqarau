package telegrambot

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestSetWebhook(t *testing.T) {
	t.Parallel()

	var payload map[string]any
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
			t.Fatal(err)
		}
		_, _ = w.Write([]byte(`{"ok":true}`))
	}))
	defer server.Close()

	service := New("test-token", nil)
	service.apiBaseURL = server.URL
	service.httpClient = server.Client()
	if err := service.SetWebhook(
		t.Context(),
		"https://api.adalqarau.kz"+WebhookPath,
		"test_secret",
	); err != nil {
		t.Fatal(err)
	}
	if payload["secret_token"] != "test_secret" {
		t.Fatalf("payload = %#v", payload)
	}
}

func TestSetWebhookRejectsInvalidConfiguration(t *testing.T) {
	t.Parallel()

	service := New("test-token", nil)
	if err := service.SetWebhook(t.Context(), "http://example.com", "test_secret"); err == nil {
		t.Fatal("SetWebhook() error = nil, want invalid URL error")
	}
	if err := service.SetWebhook(
		t.Context(),
		"https://example.com/telegram/webhook",
		"invalid secret",
	); err == nil {
		t.Fatal("SetWebhook() error = nil, want invalid secret error")
	}
}

func TestWebhookHandler(t *testing.T) {
	t.Parallel()

	const secret = "test_secret"
	tests := []struct {
		name       string
		method     string
		secret     string
		body       string
		wantStatus int
	}{
		{
			name: "valid update", method: http.MethodPost, secret: secret,
			body: `{"update_id":1}`, wantStatus: http.StatusNoContent,
		},
		{
			name: "wrong method", method: http.MethodGet, secret: secret,
			body: `{}`, wantStatus: http.StatusMethodNotAllowed,
		},
		{
			name: "wrong secret", method: http.MethodPost, secret: "wrong",
			body: `{}`, wantStatus: http.StatusUnauthorized,
		},
		{
			name: "invalid JSON", method: http.MethodPost, secret: secret,
			body: `{`, wantStatus: http.StatusBadRequest,
		},
	}

	service := New("test-token", nil)
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(tt.method, WebhookPath, strings.NewReader(tt.body))
			req.Header.Set(_telegramSecretHeader, tt.secret)
			response := httptest.NewRecorder()

			service.WebhookHandler(secret).ServeHTTP(response, req)

			if response.Code != tt.wantStatus {
				t.Fatalf("status = %d, want %d", response.Code, tt.wantStatus)
			}
		})
	}
}

func TestWebhookHandlerProcessesConnectCommand(t *testing.T) {
	t.Parallel()

	generator := &connectCodeGeneratorFake{code: "123456"}
	service := New("test-token", generator)
	request := httptest.NewRequest(
		http.MethodPost,
		WebhookPath,
		strings.NewReader(`{
			"update_id": 1,
			"message": {
				"text": "/start connect",
				"chat": {"id": 12345},
				"from": {"id": 67890}
			}
		}`),
	)
	request.Header.Set(_telegramSecretHeader, "test_secret")
	ctx, cancel := context.WithCancel(request.Context())
	cancel()
	request = request.WithContext(ctx)

	service.WebhookHandler("test_secret").ServeHTTP(httptest.NewRecorder(), request)

	if generator.calls != 1 || generator.telegramID != 67890 {
		t.Fatalf("generator calls = %d, telegram ID = %d", generator.calls, generator.telegramID)
	}
}

type connectCodeGeneratorFake struct {
	code       string
	err        error
	calls      int
	telegramID int64
}

func (f *connectCodeGeneratorFake) GenerateConnectCode(
	_ context.Context,
	telegramID int64,
) (string, error) {
	f.calls++
	f.telegramID = telegramID
	return f.code, f.err
}
