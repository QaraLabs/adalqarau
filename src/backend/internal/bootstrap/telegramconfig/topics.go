package telegramconfig

import (
	"context"
	"strconv"

	"github.com/QaraLabs/adalqarau/src/backend/config"
	telegramservice "github.com/QaraLabs/adalqarau/src/backend/internal/service/telegram"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/logger"
)

func TopicIDs(ctx context.Context, topics config.ConfigTelegramTopics) telegramservice.TopicIDs {
	result := telegramservice.TopicIDs{}

	if value, err := strconv.Atoi(topics.Errors); err == nil {
		result.Errors = value
	} else if topics.Errors != "" && topics.Errors != "0" {
		logger.Warnf(ctx, "Error parsing telegram errors topic ID: %v", err)
	}
	if value, err := strconv.Atoi(topics.Unloads); err == nil {
		result.Unloads = value
	} else if topics.Unloads != "" && topics.Unloads != "0" {
		logger.Warnf(ctx, "Error parsing telegram unloads topic ID: %v", err)
	}
	if value, err := strconv.Atoi(topics.UserActions); err == nil {
		result.UserActions = value
	} else if topics.UserActions != "" && topics.UserActions != "0" {
		logger.Warnf(ctx, "Error parsing telegram user_actions topic ID: %v", err)
	}
	return result
}
