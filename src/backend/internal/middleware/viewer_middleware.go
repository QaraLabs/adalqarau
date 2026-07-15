package middleware

import (
	"fmt"
	"net/http"

	context_info "github.com/QaraLabs/adalqarau/src/backend/internal/tools/context_info"
	human_error "github.com/QaraLabs/adalqarau/src/backend/internal/tools/human_error"
)

func ViewerAccessMiddleware(next http.Handler) http.Handler {
	const op = "middleware.ViewerAccessMiddleware"
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		roles, ok := context_info.GetRoles(r.Context())
		if ok && roles.IsViewerOnly() {
			if r.Method != http.MethodGet && r.Method != http.MethodHead {
				human_error.SetHTTPError(
					w,
					human_error.AccessDenied(
						fmt.Errorf("%s: viewer role only have read-only access", op),
						"Роль 'viewer' разрешает только чтение",
					),
				)
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}
