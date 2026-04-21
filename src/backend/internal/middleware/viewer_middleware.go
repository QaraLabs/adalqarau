package middleware

import (
	"fmt"
	"net/http"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/auth"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/context_info"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/human_error"
)

func ViewerAccessMiddleware(next http.Handler) http.Handler {
	const op = "ViewerAccessMiddleware"
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		roles, ok := r.Context().Value(context_info.RolesContextKey).(auth.UserRoles)
		if ok && roles.HasRole(auth.UserRoleViewer) {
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
