// Package syncing synchronizes contracts from the procurement source: the
// incremental windows of updates, the archival backfill of each financial
// year, and the participants of the tenders they refer to. River jobs in
// internal/bootstrap/jobs decide when each runs and how often it is retried;
// this package keeps the progress that belongs to the domain.
package syncing
