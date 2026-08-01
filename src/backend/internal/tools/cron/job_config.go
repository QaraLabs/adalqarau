package cron

import "github.com/QaraLabs/adalqarau/src/backend/config"

func JobTimeout(jobConfig config.JobConfig) string {
	switch c := jobConfig.(type) {
	case config.ConfigCronJobsCleanupExpiredCache:
		return c.Timeout
	case config.ConfigCronJobsCollectEnstruPrices:
		return c.Timeout
	case config.ConfigCronJobsProcessAnomalousPrices:
		return c.Timeout
	case config.ConfigCronJobsProcessContractDiff:
		return c.Timeout
	case config.ConfigCronJobsProcessContractFragmentation:
		return c.Timeout
	case config.ConfigCronJobsProcessDumpingContracts:
		return c.Timeout
	case config.ConfigCronJobsProcessJointBidders:
		return c.Timeout
	case config.ConfigCronJobsProcessMinimalDumpingContracts:
		return c.Timeout
	case config.ConfigCronJobsProcessPairs:
		return c.Timeout
	case config.ConfigCronJobsProcessProblematicContracts:
		return c.Timeout
	case config.ConfigCronJobsProcessRiskIndicators:
		return c.Timeout
	case config.ConfigCronJobsProcessSuspiciousContracts:
		return c.Timeout
	case config.ConfigCronJobsSyncContracts:
		return c.Timeout
	default:
		return ""
	}
}

func JobMaxAttempts(jobConfig config.JobConfig) int {
	var attempts int
	switch c := jobConfig.(type) {
	case config.ConfigCronJobsCleanupExpiredCache:
		attempts = c.RetryAttempts
	case config.ConfigCronJobsCollectEnstruPrices:
		attempts = c.RetryAttempts
	case config.ConfigCronJobsProcessAnomalousPrices:
		attempts = c.RetryAttempts
	case config.ConfigCronJobsProcessContractDiff:
		attempts = c.RetryAttempts
	case config.ConfigCronJobsProcessContractFragmentation:
		attempts = c.RetryAttempts
	case config.ConfigCronJobsProcessDumpingContracts:
		attempts = c.RetryAttempts
	case config.ConfigCronJobsProcessJointBidders:
		attempts = c.RetryAttempts
	case config.ConfigCronJobsProcessMinimalDumpingContracts:
		attempts = c.RetryAttempts
	case config.ConfigCronJobsProcessPairs:
		attempts = c.RetryAttempts
	case config.ConfigCronJobsProcessProblematicContracts:
		attempts = c.RetryAttempts
	case config.ConfigCronJobsProcessRiskIndicators:
		attempts = c.RetryAttempts
	case config.ConfigCronJobsProcessSuspiciousContracts:
		attempts = c.RetryAttempts
	case config.ConfigCronJobsSyncContracts:
		attempts = c.RetryAttempts
	}
	if attempts <= 0 {
		return 1
	}
	return attempts
}
