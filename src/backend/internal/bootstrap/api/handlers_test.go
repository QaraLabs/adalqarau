package api

import (
	"net/http/httptest"
	"testing"

	"github.com/QaraLabs/adalqarau/src/backend/internal/bootstrap/version"
)

func TestShortHashReportsBuildRevision(t *testing.T) {
	previous := version.Commit
	t.Cleanup(func() { version.Commit = previous })
	for _, test := range []struct {
		name, override, commit, want string
	}{
		{"linked revision", "", "abcdef1234567890", "abcdef1234567890\n"},
		{"legacy override", "custom", "abcdef1234567890", "custom\n"},
		{"development", "", "unknown", "development\n"},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Setenv("BUILD_HASH", test.override)
			version.Commit = test.commit
			response := httptest.NewRecorder()
			ShortHashHandler(response, nil, nil)
			if got := response.Body.String(); got != test.want {
				t.Fatalf("revision = %q, want %q", got, test.want)
			}
		})
	}
}
