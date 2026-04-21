package indicator_test

import (
	"context"
	"errors"
	"testing"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/indicator"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// mockProcessor is a mock implementation of the Processor interface for testing.
type mockProcessor struct {
	processFunc func(ctx context.Context) error
}

func (m *mockProcessor) Process(ctx context.Context) error {
	if m.processFunc != nil {
		return m.processFunc(ctx)
	}
	return nil
}

func TestProcessor_Interface(t *testing.T) {
	t.Parallel()

	// Verify mockProcessor implements the Processor interface
	var _ indicator.Processor = (*mockProcessor)(nil)
}

func TestProcessor_Process_Success(t *testing.T) {
	t.Parallel()

	ctx := t.Context()
	processed := false

	processor := &mockProcessor{
		processFunc: func(_ context.Context) error {
			processed = true
			return nil
		},
	}

	err := processor.Process(ctx)

	require.NoError(t, err)
	assert.True(t, processed)
}

func TestProcessor_Process_Error(t *testing.T) {
	t.Parallel()

	ctx := t.Context()
	expectedErr := errors.New("processing failed")

	processor := &mockProcessor{
		processFunc: func(_ context.Context) error {
			return expectedErr
		},
	}

	err := processor.Process(ctx)

	require.Error(t, err)
	assert.Equal(t, expectedErr, err)
}

func TestProcessor_Process_ContextCancellation(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithCancel(t.Context())
	cancel() // Cancel immediately

	processor := &mockProcessor{
		processFunc: func(ctx context.Context) error {
			select {
			case <-ctx.Done():
				return ctx.Err()
			default:
				return nil
			}
		},
	}

	err := processor.Process(ctx)

	require.Error(t, err)
	assert.Equal(t, context.Canceled, err)
}

func TestProcessor_MultipleProcessors(t *testing.T) {
	t.Parallel()

	ctx := t.Context()
	processedCount := 0

	processors := []indicator.Processor{
		&mockProcessor{
			processFunc: func(_ context.Context) error {
				processedCount++
				return nil
			},
		},
		&mockProcessor{
			processFunc: func(_ context.Context) error {
				processedCount++
				return nil
			},
		},
		&mockProcessor{
			processFunc: func(_ context.Context) error {
				processedCount++
				return nil
			},
		},
	}

	for _, p := range processors {
		err := p.Process(ctx)
		require.NoError(t, err)
	}

	assert.Equal(t, 3, processedCount)
}

func TestProcessor_StopsOnError(t *testing.T) {
	t.Parallel()

	ctx := t.Context()
	processedCount := 0

	processors := []indicator.Processor{
		&mockProcessor{
			processFunc: func(_ context.Context) error {
				processedCount++
				return nil
			},
		},
		&mockProcessor{
			processFunc: func(_ context.Context) error {
				processedCount++
				return errors.New("error on second processor")
			},
		},
		&mockProcessor{
			processFunc: func(_ context.Context) error {
				processedCount++
				return nil
			},
		},
	}

	var finalErr error
	for _, p := range processors {
		err := p.Process(ctx)
		if err != nil {
			finalErr = err
			break
		}
	}

	require.Error(t, finalErr)
	assert.Equal(t, 2, processedCount, "should stop after error")
}
