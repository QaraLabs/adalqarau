package jobs

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/riverdriver/riverpgxv5"
)

// Waker lets request handlers start a drain right away instead of waiting for
// the periodic sweep. It only inserts jobs; the engine works them.
type Waker struct {
	client *river.Client[pgx.Tx]
}

func NewWaker(pool *pgxpool.Pool) (*Waker, error) {
	client, err := river.NewClient(riverpgxv5.New(pool), &river.Config{Schema: RiverSchema})
	if err != nil {
		return nil, fmt.Errorf("create River insert client: %w", err)
	}
	return &Waker{client: client}, nil
}

// WakeUnloads asks the engine to process pending unload requests.
func (w *Waker) WakeUnloads(ctx context.Context) error {
	if _, err := w.client.Insert(ctx, DrainArgs{Queue: DrainUnloads, WakeID: uuid.NewString()}, nil); err != nil {
		return fmt.Errorf("wake unload drain: %w", err)
	}
	return nil
}
