package internal

import (
	"fmt"
	"net/http"
	"os"
)

func ShortHashHandler(w http.ResponseWriter, _ *http.Request, _ map[string]string) {
	buildHash := os.Getenv("BUILD_HASH")
	if buildHash == "" {
		buildHash = "development"
	}
	fmt.Fprintln(w, buildHash)
}
