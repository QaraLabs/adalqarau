package activetenders

import (
	"testing"
	"time"

	"connectrpc.com/connect"
	modelauth "github.com/QaraLabs/adalqarau/src/backend/internal/model/auth"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/region"
	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/active_tenders/v1"
	context_info "github.com/QaraLabs/adalqarau/src/backend/internal/tools/context_info"
)

func TestListActiveTendersRejectsAnalystRole(t *testing.T) {
	ctx := context_info.SetContextInfo(t.Context(), context_info.ContextInfo{
		UserID: 1, Username: "analyst", Regions: region.Regions{region.Astana},
		Roles: modelauth.UserRoles{modelauth.UserRoleUser},
	})
	_, err := New(nil).ListActiveTenders(ctx, connect.NewRequest(&pb.ListActiveTendersRequest{}))
	if connect.CodeOf(err) != connect.CodePermissionDenied {
		t.Fatalf("code = %s, want permission_denied", connect.CodeOf(err))
	}
}

func TestFormatTimestampPreservesTimezone(t *testing.T) {
	value := time.Date(2026, 9, 4, 18, 0, 0, 0, time.FixedZone("ALMT", 5*60*60))
	if got := formatTimestamp(value); got != "2026-09-04T18:00:00+05:00" {
		t.Fatalf("formatTimestamp() = %q", got)
	}
}
