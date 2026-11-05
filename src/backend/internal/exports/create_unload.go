package exports

import (
	"context"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
)

// CreateUnload records a request together with the work that generates it.
func (s *Service) CreateUnload(ctx context.Context, unload export.Unload) (int64, error) {
	return s.repo.CreateUnload(ctx, unload, s.queue.EnqueueUnloadTx)
}
