package telegram

import (
	"context"

	context_info "github.com/QaraLabs/adalqarau/src/backend/internal/tools/context_info"
)

func (s *Service) shouldSuppressE2ETelegram(
	ctx context.Context,
	_ string,
) (bool, error) {
	return context_info.IsE2E(ctx), nil
}
