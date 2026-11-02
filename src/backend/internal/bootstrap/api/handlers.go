package api

import (
	"fmt"
	"net/http"
	"os"

	"github.com/QaraLabs/adalqarau/src/backend/internal/bootstrap/version"
)

func ShortHashHandler(w http.ResponseWriter, _ *http.Request, _ map[string]string) {
	buildHash := os.Getenv("BUILD_HASH")
	if buildHash == "" && version.Commit != "unknown" {
		buildHash = version.Commit
	}
	if buildHash == "" {
		buildHash = "development"
	}
	fmt.Fprintln(w, buildHash)
}
