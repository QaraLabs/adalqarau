package build

import (
	"context"
	"testing"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/internal/analytics/chtest"
)

func TestSharedPublishedLookupOutlivesItsFirstReader(t *testing.T) {
	t.Parallel()

	manager, err := NewManager(chtest.Open(t), Options{Retention: 1})
	if err != nil {
		t.Fatal(err)
	}
	if err = manager.db.Exec(t.Context(),
		"INSERT INTO builds (build_id, status, created_at, published_at) VALUES ('b1', 'published', now(), now())"); err != nil {
		t.Fatalf("publish a build: %v", err)
	}
	// The lookup reads the clock before it reads the registry.
	entered, release := make(chan struct{}, 1), make(chan struct{})
	manager.now = func() time.Time {
		select {
		case entered <- struct{}{}:
		default:
		}
		<-release
		return time.Now()
	}
	read := func(ctx context.Context) <-chan error {
		done := make(chan error, 1)
		go func() {
			_, readErr := manager.Published(ctx)
			done <- readErr
		}()
		return done
	}

	firstCtx, disconnectFirst := context.WithCancel(t.Context())
	first := read(firstCtx)
	<-entered
	second := read(t.Context())
	// The second reader has to join the lookup of the first one. If it is late,
	// it reads the registry itself and the test passes without proof.
	time.Sleep(100 * time.Millisecond)
	disconnectFirst()
	close(release)
	<-first
	if err = <-second; err != nil {
		t.Errorf("a disconnected reader failed another one: %v", err)
	}
}
