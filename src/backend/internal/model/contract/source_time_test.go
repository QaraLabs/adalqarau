package contract

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNormalizeOWSTime(t *testing.T) {
	t.Parallel()

	assert.Equal(t, "2026-09-04T12:30:00+05:00", NormalizeOWSTime("2026-09-04T12:30:00"))
	assert.Equal(t, "2023-09-04T12:30:00+06:00", NormalizeOWSTime("2023-09-04 12:30:00"))
	assert.Equal(t, "2026-09-04T12:30:00+06:00", NormalizeOWSTime("2026-09-04T12:30:00+06:00"))
	assert.Equal(t, "", NormalizeOWSTime("not-a-date"))
}
