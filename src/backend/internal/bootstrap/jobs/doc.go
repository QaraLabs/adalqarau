// Package jobs composes the background job engine on River.
//
// River records and executes every job: scheduled jobs from config.yaml,
// the steps of the nightly analysis, contract synchronization, and exports.
// This package declares each kind of job, the queue it runs on, its retries
// and timeout, and its worker. Control lets the API insert and inspect jobs
// without working them.
package jobs
