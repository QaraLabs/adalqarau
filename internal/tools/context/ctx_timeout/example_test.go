package ctx_timeout_test

import (
	"context"
	"fmt"
	"time"

	timeoutCtx "github.com/DACA-Project/daca-api/internal/tools/context/ctx_timeout"
)

// ExampleExecuteWithTelegramTimeout demonstrates the recommended approach for Telegram operations.
func ExampleExecuteWithTelegramTimeout() {
	ctx := context.Background()

	err := timeoutCtx.ExecuteWithTelegramTimeout(ctx, func(_ context.Context) error {
		// Your Telegram API code here
		// The context already has the appropriate timeout applied
		fmt.Println("Sending Telegram message...")
		return nil
	})
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}

	fmt.Println("Message sent successfully")
	// Output: Sending Telegram message...
	// Message sent successfully
}

// ExampleExecuteWithS3TimeoutResult demonstrates how to use the result-returning version.
func ExampleExecuteWithS3TimeoutResult() {
	ctx := context.Background()

	data, err := timeoutCtx.ExecuteWithS3TimeoutResult(
		ctx,
		func(_ context.Context) ([]byte, error) {
			// Your S3 operation here
			fmt.Println("Downloading from S3...")
			return []byte("file contents"), nil
		},
	)
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}

	fmt.Printf("Downloaded %d bytes\n", len(data))
	// Output: Downloading from S3...
	// Downloaded 13 bytes
}

// ExampleWithTimeoutExecute demonstrates custom timeout usage.
func ExampleWithTimeoutExecute() {
	ctx := context.Background()

	// Use a custom timeout of 5 seconds
	err := timeoutCtx.WithTimeoutExecute(ctx, 5*time.Second, func(_ context.Context) error {
		// Your custom operation here
		fmt.Println("Performing custom operation...")
		return nil
	})
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}

	fmt.Println("Operation completed")
	// Output: Performing custom operation...
	// Operation completed
}

// Example_migration shows how to migrate from old to new approach.
func Example_migration() {
	ctx := context.Background()

	// OLD approach (still works but not recommended for new code)
	func() {
		ctxWithTimeout, cancel := timeoutCtx.WithVaultTimeout(ctx)
		defer cancel()

		// Your Vault operation here
		_ = ctxWithTimeout // Use the context in real code
		fmt.Println("Old approach: Vault operation")
	}()

	// NEW approach (recommended)
	err := timeoutCtx.ExecuteWithVaultTimeout(ctx, func(_ context.Context) error {
		// Your Vault operation here
		fmt.Println("New approach: Vault operation")
		return nil
	})
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}

	// Output: Old approach: Vault operation
	// New approach: Vault operation
}
