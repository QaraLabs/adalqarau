package admin

import (
	"testing"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/auth"
	pbshared "github.com/QaraLabs/adalqarau/src/backend/internal/pb/shared/v1"
)

func TestAdminRoleIDsNormalizeUnsupportedRoles(t *testing.T) {
	got := adminRoleIDs([]pbshared.UserRole{
		pbshared.UserRole_USER_ROLE_ADMIN,
		pbshared.UserRole_USER_ROLE_VIEWER,
		pbshared.UserRole_USER_ROLE_UNSPECIFIED,
		pbshared.UserRole(99),
	})
	want := []int32{
		int32(auth.UserRoleAdmin),
		int32(auth.UserRoleViewer),
		int32(auth.UserRoleUser),
		int32(auth.UserRoleUser),
	}
	if len(got) != len(want) {
		t.Fatalf("adminRoleIDs() length = %d, want %d", len(got), len(want))
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("adminRoleIDs()[%d] = %d, want %d", i, got[i], want[i])
		}
	}
}

func TestAdminRoleIDsToProtoNormalizesUnsupportedRoles(t *testing.T) {
	got := adminRoleIDsToProto([]int32{
		int32(auth.UserRoleUser),
		int32(auth.UserRoleAdmin),
		int32(auth.UserRoleViewer),
		99,
	})
	want := []pbshared.UserRole{
		pbshared.UserRole_USER_ROLE_USER,
		pbshared.UserRole_USER_ROLE_ADMIN,
		pbshared.UserRole_USER_ROLE_VIEWER,
		pbshared.UserRole_USER_ROLE_UNSPECIFIED,
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("adminRoleIDsToProto()[%d] = %v, want %v", i, got[i], want[i])
		}
	}
}
