package telegram

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/telegram"
)

func TestClientSetWebhook(t *testing.T) {
	t.Parallel()

	var payload map[string]any
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/bottest-token/setWebhook" {
			t.Fatalf("path = %q", r.URL.Path)
		}
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
			t.Fatal(err)
		}
		_, _ = w.Write([]byte(`{"ok":true}`))
	}))
	defer server.Close()

	client := NewBotClient("test-token")
	client.baseURL = server.URL
	client.httpClient = server.Client()
	client.httpClient.Timeout = requestTimeout
	if err := client.SetWebhook(t.Context(), "https://api.example/telegram/webhook", "secret"); err != nil {
		t.Fatal(err)
	}
	if payload["secret_token"] != "secret" {
		t.Fatalf("payload = %#v", payload)
	}
	if client.httpClient.Timeout != 10*time.Second {
		t.Fatalf("timeout = %s", client.httpClient.Timeout)
	}
}

func TestClientSendsBotCommands(t *testing.T) {
	t.Parallel()

	paths := make(chan string, 3)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		paths <- r.URL.Path
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	client := NewBotClient("test-token")
	client.baseURL = server.URL
	client.httpClient = server.Client()
	if err := client.SendMessage(t.Context(), 1, "hello", telegram.InlineKeyboardMarkup{}); err != nil {
		t.Fatal(err)
	}
	if err := client.AnswerCallbackQuery(t.Context(), "query"); err != nil {
		t.Fatal(err)
	}
	if err := client.EditMessageReplyMarkup(t.Context(), 1, 2, telegram.InlineKeyboardMarkup{}); err != nil {
		t.Fatal(err)
	}

	want := []string{
		"/bottest-token/sendMessage",
		"/bottest-token/answerCallbackQuery",
		"/bottest-token/editMessageReplyMarkup",
	}
	for _, expected := range want {
		if got := <-paths; got != expected {
			t.Fatalf("path = %q, want %q", got, expected)
		}
	}
}

func TestClientRedactsTokenFromTransportError(t *testing.T) {
	t.Parallel()

	client := NewBotClient("sensitive-token")
	client.baseURL = "://invalid"
	err := client.SendMessage(t.Context(), 1, "hello", telegram.InlineKeyboardMarkup{})
	if err == nil {
		t.Fatal("SendMessage() error = nil")
	}
	if strings.Contains(err.Error(), "sensitive-token") {
		t.Fatalf("error leaked token: %v", err)
	}
}
