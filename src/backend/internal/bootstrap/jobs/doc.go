// Package jobs composes the background job engine.
//
// River executes work on named queues, each with its own concurrency limit.
// The scheduled_runs table stays the durable record of every job occurrence:
// the scheduler adds a pending row when a cron expression fires, the admin API
// adds one for a manual run, and the nightly pipeline adds one per step. The
// dispatcher is the single path that turns a ready row into a River job, and
// the worker mirrors what happens to that job back onto the row.
package jobs
