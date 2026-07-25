package jointbidders

import (
	"context"
	"time"
)

func (s *Service) Process(ctx context.Context, windowEnd time.Time) (bool, error) {
	return s.repository.Process(ctx, windowEnd)
}
