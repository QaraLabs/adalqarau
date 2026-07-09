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
	case config.ConfigCronJobsProcessFrequentCobiddersPairs:
		return c.Timeout
	case config.ConfigCronJobsProcessFrequentCobiddersTriples:
		return c.Timeout
	case config.ConfigCronJobsProcessMinimalDumpingContracts:
		return c.Timeout
	case config.ConfigCronJobsProcessPairs:
		return c.Timeout
	case config.ConfigCronJobsProcessProblematicContracts:
		return c.Timeout
	case config.ConfigCronJobsProcessRiskIndicators:
		return c.Timeout
	case config.ConfigCronJobsProcessUnloadRequests:
		return c.Timeout
	case config.ConfigCronJobsProcessAnalytics:
		return c.Timeout
	case config.ConfigCronJobsProcessSuspiciousContracts:
		return c.Timeout
	default:
		return ""
	}
}
