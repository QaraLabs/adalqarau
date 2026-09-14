package cron

import "github.com/QaraLabs/adalqarau/src/backend/config"

func JobMaxAttempts(jobConfig config.JobConfig) int {
	attempts := jobConfig.GetRetryAttempts()
	if attempts <= 0 {
		return 1
	}
	return attempts
}
