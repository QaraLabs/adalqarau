package jobs

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/internal/bootstrap/version"
	scheduledrunrepo "github.com/QaraLabs/adalqarau/src/backend/internal/repository/scheduledrun"
)

// fingerprintOf identifies the inputs of a stateless analysis step: the code
// revision, the ingested data generation, the business configuration, and the
// newest recomputed result among the steps it follows.
//
// The ISO week is part of it so every step recomputes at least weekly even
// when nothing was ingested. That bounds the drift of calculations that
// depend on the current date.
func fingerprintOf(
	jobName string,
	state scheduledrunrepo.InputState,
	upstreamRunID int64,
	scheduledAt time.Time,
) string {
	year, week := scheduledAt.UTC().ISOWeek()
	sum := sha256.Sum256(fmt.Appendf(nil, "%s|%s|%d|%s|%d|%d-W%02d",
		jobName, version.Commit, state.Generation, state.ConfigHash, upstreamRunID, year, week))
	return hex.EncodeToString(sum[:])
}
