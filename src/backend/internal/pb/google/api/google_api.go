// Package api is a stub package that re-exports google.golang.org/genproto/googleapis/api.
// This exists because buf managed mode generates imports with our project prefix.
package api

import (
	// Re-export google.api packages for use by buf-generated code.
	_ "google.golang.org/genproto/googleapis/api/annotations"
)
