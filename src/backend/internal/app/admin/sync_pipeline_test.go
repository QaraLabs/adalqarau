package admin

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestFormatSyncTimeIncludesTimezone(t *testing.T) {
	value := time.Date(2026, time.August, 3, 13, 44, 32, 0, time.FixedZone("ALMT", 5*60*60))

	assert.Equal(t, "2026-08-03T08:44:32Z", formatSyncTime(value))
}
