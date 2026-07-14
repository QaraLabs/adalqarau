package postgreskv

import (
	"context"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
)

type Queries interface {
	CheckKVHealth(ctx context.Context) (int32, error)
	DeleteKV(ctx context.Context, kvKey string) error
	DeleteKVPattern(ctx context.Context, kvKeyPattern string) error
	GetKV(ctx context.Context, kvKey string) (string, error)
	SetKV(ctx context.Context, arg db.SetKVParams) error
}
