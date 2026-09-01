package admin

import (
	"testing"
	"time"

	adminmodel "github.com/QaraLabs/adalqarau/src/backend/internal/model/admin"
	authmodel "github.com/QaraLabs/adalqarau/src/backend/internal/model/auth"
	pbshared "github.com/QaraLabs/adalqarau/src/backend/internal/pb/shared/v1"
)

func TestUserRolesFromProtoNormalizesUnsupportedRoles(t *testing.T) {
	got := userRolesFromProto([]pbshared.UserRole{
		pbshared.UserRole_USER_ROLE_ADMIN,
		pbshared.UserRole_USER_ROLE_VIEWER,
		pbshared.UserRole_USER_ROLE_UNSPECIFIED,
		pbshared.UserRole(99),
	})
	want := authmodel.UserRoles{
		authmodel.UserRoleAdmin,
		authmodel.UserRoleViewer,
		authmodel.UserRoleUser,
		authmodel.UserRoleUser,
	}
	for index := range want {
		if got[index] != want[index] {
			t.Fatalf("userRolesFromProto()[%d] = %d, want %d", index, got[index], want[index])
		}
	}
}

func TestIndicatorAccessFlagToProtoPreservesContract(t *testing.T) {
	updatedAt := time.Date(2026, time.September, 1, 12, 34, 56, 0, time.UTC)
	got := indicatorAccessFlagToProto(adminmodel.IndicatorAccessFlag{
		Indicator: adminmodel.IndicatorContractFragmentation,
		Enabled:   true, AllowedRoleIDs: []int32{
			int32(authmodel.UserRoleAdmin), int32(authmodel.UserRoleViewer), 99,
		},
		UpdatedAt: &updatedAt,
	})

	if got.GetIndicator() != pbshared.SortIndicator_SORT_INDICATOR_CONTRACT_FRAGMENTATION {
		t.Fatalf("indicator = %v", got.GetIndicator())
	}
	if !got.GetEnabled() {
		t.Fatal("enabled = false")
	}
	wantRoles := []pbshared.UserRole{
		pbshared.UserRole_USER_ROLE_ADMIN,
		pbshared.UserRole_USER_ROLE_VIEWER,
		pbshared.UserRole_USER_ROLE_UNSPECIFIED,
	}
	for index := range wantRoles {
		if got.GetAllowedRoles()[index] != wantRoles[index] {
			t.Fatalf("allowed_roles[%d] = %v, want %v", index, got.GetAllowedRoles()[index], wantRoles[index])
		}
	}
	if got.GetUpdatedAt() != "2026-09-01 12:34:56" {
		t.Fatalf("updated_at = %q", got.GetUpdatedAt())
	}
}
