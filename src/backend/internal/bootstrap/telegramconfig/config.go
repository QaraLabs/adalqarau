package telegramconfig

import (
	"fmt"
	"strconv"

	"github.com/QaraLabs/adalqarau/src/backend/config"
	telegramservice "github.com/QaraLabs/adalqarau/src/backend/internal/service/telegram"
)

// Values contains the validated Telegram settings shared by every process that
// sends operational notifications.
type Values struct {
	ChatID   int64
	TopicIDs telegramservice.TopicIDs
}

// Parse validates Telegram identifiers once so API and worker processes apply
// the same startup policy. Topic IDs are optional; an empty value is equivalent
// to zero, which sends messages to the chat's default topic.
func Parse(cfg config.ConfigTelegram) (Values, error) {
	chatID, err := strconv.ParseInt(cfg.ChatId, 10, 64)
	if err != nil {
		return Values{}, fmt.Errorf("chat_id: %w", err)
	}

	errorsTopic, err := parseOptionalTopic("topics.errors", cfg.Topics.Errors)
	if err != nil {
		return Values{}, err
	}
	unloadsTopic, err := parseOptionalTopic("topics.unloads", cfg.Topics.Unloads)
	if err != nil {
		return Values{}, err
	}
	userActionsTopic, err := parseOptionalTopic("topics.user_actions", cfg.Topics.UserActions)
	if err != nil {
		return Values{}, err
	}

	return Values{
		ChatID: chatID,
		TopicIDs: telegramservice.TopicIDs{
			Errors:      errorsTopic,
			Unloads:     unloadsTopic,
			UserActions: userActionsTopic,
		},
	}, nil
}

func parseOptionalTopic(name, value string) (int, error) {
	if value == "" {
		return 0, nil
	}
	parsed, err := strconv.Atoi(value)
	if err != nil {
		return 0, fmt.Errorf("%s: %w", name, err)
	}
	return parsed, nil
}
