package main

import (
	"fmt"
	"os"

	bootstrapruntime "github.com/QaraLabs/adalqarau/src/backend/internal/bootstrap/runtime"
)

func main() {
	if err := bootstrapruntime.Run(); err != nil {
		_, _ = fmt.Fprintf(os.Stderr, "adalqarau-runtime: %v\n", err)
		os.Exit(1)
	}
}
