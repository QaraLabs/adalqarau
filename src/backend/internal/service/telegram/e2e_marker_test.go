package telegram

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestMarkE2ENotification(t *testing.T) {
	t.Run("marks configured authenticated username", func(t *testing.T) {
		t.Setenv("E2E_TEST_USERNAMES", "other-user, e2e-user@example.com")

		assert.Equal(
			t,
			"[E2E TEST]\nmessage",
			markE2ENotification("E2E-USER@example.com", "message"),
		)
	})

	t.Run("preserves ordinary notification", func(t *testing.T) {
		t.Setenv("E2E_TEST_USERNAMES", "e2e-user@example.com")

		assert.Equal(t, "message", markE2ENotification("regular-user", "message"))
	})
}
