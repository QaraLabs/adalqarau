package telegram_test

import (
	"context"
	"testing"
	"time"

	authmodel "github.com/QaraLabs/adalqarau/src/backend/internal/model/auth"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/common"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/region"
	"github.com/QaraLabs/adalqarau/src/backend/internal/service/telegram"
	"github.com/QaraLabs/adalqarau/src/backend/internal/service/telegram/mocks"
	context_info "github.com/QaraLabs/adalqarau/src/backend/internal/tools/context_info"
	"github.com/gojuno/minimock/v3"
	"github.com/stretchr/testify/require"
)

func TestE2ETelegramSuppression(t *testing.T) {
	mc := minimock.NewController(t)
	adapter := mocks.NewAdapterMock(mc)
	kvStore := mocks.NewKeyValueStoreMock(mc)
	service := telegram.New(adapter, telegramQueriesWithUser("e2e-user", nil), kvStore, telegram.TopicIDs{})

	t.Run("suppresses async unload and report paths by durable context", func(t *testing.T) {
		ctx := context_info.SetE2EProvenance(context.Background(), 1, "5d1c2c86-8529-44f7-8213-209059756f84")
		unload := export.Unload{
			Author: "e2e-user", Indicator: export.IndicatorContractDiff, Status: export.UnloadStatusCreated,
		}
		require.NoError(t, service.NotifyUnloadCreated(ctx, unload))
		unload.Status = export.UnloadStatusCompleted
		unload.URL = "https://objects.example/e2e/report.csv"
		require.NoError(t, service.NotifyUnloadCompleted(ctx, unload))
		require.NoError(t, service.NotifyUserUnloadCompleted(ctx, unload))
		require.NoError(t, service.NotifyCompanyReportGenerated(
			ctx,
			"e2e-user",
			"123456789012",
			"https://objects.example/e2e/company-report.xlsx",
		))
	})

	t.Run("suppresses authenticated close user and error paths from context", func(t *testing.T) {
		ctx := context_info.SetContextInfo(context.Background(), context_info.ContextInfo{
			UserID: 1, Username: "e2e-user", Regions: region.AllConcreteRegions(),
			Roles: authmodel.UserRoles{authmodel.UserRoleAdmin}, IsE2E: true,
		})
		require.NoError(t, service.NotifyCloseIndicator(ctx, common.UpdateRequest{
			Login:       "e2e-user",
			Indicator:   export.IndicatorContractDiff,
			IndicatorID: 123,
			Status:      common.Done,
			CreatedAt:   time.Now(),
		}))
		require.NoError(t, service.SendNotificationToUser(ctx, "e2e-user", "sensitive payload"))
		require.NoError(t, service.SendNotificationToAdminChat(ctx, "sensitive payload"))
	})
}
