package unloadexcel

import (
	"context"
	"fmt"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
	context_info "github.com/QaraLabs/adalqarau/src/backend/internal/tools/context_info"
)

func unloadAccessScope(ctx context.Context, adminOverride bool) (export.AccessScope, error) {
	info, err := context_info.GetContextInfo(ctx)
	if err != nil {
		return export.AccessScope{}, fmt.Errorf("resolve authenticated unload principal: %w", err)
	}
	if info.UserID <= 0 {
		return export.AccessScope{}, fmt.Errorf("resolve authenticated unload principal: invalid user ID")
	}
	regionIDs, allRegions := info.Regions.AccessFilterInt32s()

	return export.AccessScope{
		UserID:        info.UserID,
		Login:         info.Username,
		AdminOverride: adminOverride && info.Roles.IsAdmin(),
		AllRegions:    allRegions,
		RegionIDs:     regionIDs,
	}, nil
}
