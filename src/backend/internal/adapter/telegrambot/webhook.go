package telegrambot

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"net/http"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/telegram"
)

const (
	secretHeader = "X-Telegram-Bot-Api-Secret-Token"
	maxBodySize  = 1 << 20
)

type updateHandler interface {
	HandleUpdate(context.Context, telegram.Update)
}

// NewWebhookHandler adapts authenticated Telegram HTTP updates to the bot service.
func NewWebhookHandler(secret string, handler updateHandler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			w.Header().Set("Allow", http.MethodPost)
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		if subtle.ConstantTimeCompare(
			[]byte(r.Header.Get(secretHeader)),
			[]byte(secret),
		) != 1 {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}

		var update telegram.Update
		r.Body = http.MaxBytesReader(w, r.Body, maxBodySize)
		if err := json.NewDecoder(r.Body).Decode(&update); err != nil {
			http.Error(w, "invalid update", http.StatusBadRequest)
			return
		}
		if handler != nil {
			handler.HandleUpdate(r.Context(), update)
		}
		w.WriteHeader(http.StatusNoContent)
	})
}
