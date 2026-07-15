package telegram

import (
	"os"
	"strings"
)

const e2eNotificationPrefix = "[E2E TEST]\n"

func markE2ENotification(username, message string) string {
	candidate := strings.TrimSpace(username)
	if candidate == "" {
		return message
	}

	for configured := range strings.SplitSeq(os.Getenv("E2E_TEST_USERNAMES"), ",") {
		if strings.EqualFold(candidate, strings.TrimSpace(configured)) {
			return e2eNotificationPrefix + message
		}
	}
	return message
}
