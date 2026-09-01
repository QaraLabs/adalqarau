package admin

import (
	"testing"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/auth"
)

func TestRoleIDs(t *testing.T) {
	got := roleIDs(auth.UserRoles{
		auth.UserRoleAdmin,
		auth.UserRoleViewer,
		auth.UserRoleUser,
	})
	want := []int32{
		int32(auth.UserRoleAdmin),
		int32(auth.UserRoleViewer),
		int32(auth.UserRoleUser),
	}
	if len(got) != len(want) {
		t.Fatalf("roleIDs() length = %d, want %d", len(got), len(want))
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("roleIDs()[%d] = %d, want %d", i, got[i], want[i])
		}
	}
}
