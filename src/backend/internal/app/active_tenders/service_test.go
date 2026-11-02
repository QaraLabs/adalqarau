package activetenders

import (
	"context"
	"errors"
	"testing"
	"time"

	"connectrpc.com/connect"
	model "github.com/QaraLabs/adalqarau/src/backend/internal/model/active_tenders"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/apperror"
	modelauth "github.com/QaraLabs/adalqarau/src/backend/internal/model/auth"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/region"
	serviceconfig "github.com/QaraLabs/adalqarau/src/backend/internal/model/serviceconfig"
	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/active_tenders/v1"
	service "github.com/QaraLabs/adalqarau/src/backend/internal/service/active_tenders"
	context_info "github.com/QaraLabs/adalqarau/src/backend/internal/tools/context_info"
)

func TestListActiveTendersAllowsAuthenticatedRolesWithinRegions(t *testing.T) {
	for _, role := range []modelauth.UserRole{modelauth.UserRoleUser, modelauth.UserRoleAdmin, modelauth.UserRoleViewer, modelauth.UserRoleParticipant} {
		t.Run(role.String(), func(t *testing.T) {
			repo := &listRepository{}
			ctx := context_info.SetContextInfo(t.Context(), context_info.ContextInfo{
				UserID: 1, Username: "test", Regions: region.Regions{region.Astana}, Roles: modelauth.UserRoles{role},
			})
			response, err := New(service.NewService(repo, listConfig{}, nil)).ListActiveTenders(ctx, connect.NewRequest(&pb.ListActiveTendersRequest{}))
			if err != nil || len(response.Msg.Tenders) != 1 {
				t.Fatalf("list active tenders: response=%v, err=%v", response, err)
			}
			if repo.allRegions || len(repo.regions) != 1 || repo.regions[0] != int32(region.Astana) {
				t.Fatalf("regional access = %v, all=%t", repo.regions, repo.allRegions)
			}
			items := response.Msg.Tenders[0].Items
			if len(items) != 2 || items[0].LotId != nil || items[1].GetLotId() != 10 || items[1].HistoricalAveragePrice != nil {
				t.Fatalf("plan and lot identities were not preserved: %v", items)
			}
		})
	}
}

func TestListActiveTendersRequiresAuthentication(t *testing.T) {
	_, err := New(nil).ListActiveTenders(t.Context(), connect.NewRequest(&pb.ListActiveTendersRequest{}))
	var appErr *apperror.Error
	if !errors.As(err, &appErr) || appErr.Category() != apperror.CategoryUnauthenticated {
		t.Fatalf("error = %v, want unauthenticated application error", err)
	}
}

type listConfig struct{}

func (listConfig) GetByKey(context.Context, string) (*serviceconfig.ServiceConfig, error) {
	return &serviceconfig.ServiceConfig{Value: "365"}, nil
}

type listRepository struct {
	regions    []int32
	allRegions bool
}

func (r *listRepository) List(_ context.Context, _ int64, _, _ int32, regions []int32, all bool) ([]model.Tender, error) {
	r.regions, r.allRegions = regions, all
	return []model.Tender{{ID: 1, Items: []model.Item{{ID: 10}, {ID: 10, LotID: 10}}}}, nil
}

func (*listRepository) ReplaceWindow(context.Context, time.Time, []model.Tender) error {
	return nil
}

func TestFormatTimestampPreservesTimezone(t *testing.T) {
	value := time.Date(2026, 9, 4, 18, 0, 0, 0, time.FixedZone("ALMT", 5*60*60))
	if got := formatTimestamp(value); got != "2026-09-04T18:00:00+05:00" {
		t.Fatalf("formatTimestamp() = %q", got)
	}
}
