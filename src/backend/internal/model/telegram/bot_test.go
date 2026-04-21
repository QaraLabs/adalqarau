package telegram_test

import (
	"encoding/json"
	"testing"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/telegram"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestTelegram_Models_JSONRoundTrip(t *testing.T) {
	t.Parallel()

	upd := telegram.Update{
		UpdateID: 1,
		Message: telegram.Message{
			MessageID: 10,
			From:      telegram.User{ID: 100, FirstName: "John", LastName: "Doe", Username: "jdoe"},
			Chat:      telegram.Chat{ID: 1000, Type: "private"},
			Date:      1710000000,
			Text:      "Hello",
		},
		CallbackQuery: telegram.CallbackQuery{
			ID:              "cbq-1",
			From:            telegram.User{ID: 200, FirstName: "Alice"},
			Message:         telegram.Message{MessageID: 11},
			Data:            "payload",
			InlineMessageID: "inline-123",
		},
	}

	data, err := json.Marshal(upd)
	require.NoError(t, err)
	assert.Contains(t, string(data), "\"update_id\":1")

	var back telegram.Update
	err = json.Unmarshal(data, &back)
	require.NoError(t, err)
	assert.Equal(t, upd, back)
}

func TestTelegram_InlineKeyboard_JSON(t *testing.T) {
	t.Parallel()
	kb := telegram.InlineKeyboardMarkup{
		InlineKeyboard: [][]telegram.InlineKeyboardButton{
			{
				{Text: "Yes", CallbackData: "yes"},
				{Text: "No", CallbackData: "no", URL: "https://example.com"},
			},
		},
	}
	data, err := json.Marshal(kb)
	require.NoError(t, err)
	assert.Contains(t, string(data), "inline_keyboard")

	var back telegram.InlineKeyboardMarkup
	err = json.Unmarshal(data, &back)
	require.NoError(t, err)
	assert.Equal(t, kb, back)
}
