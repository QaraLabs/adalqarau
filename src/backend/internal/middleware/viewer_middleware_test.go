package middleware_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	mdw "github.com/QaraLabs/adalqarau/src/backend/internal/middleware"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/auth"
	context_info "github.com/QaraLabs/adalqarau/src/backend/internal/tools/context_info"
	"github.com/stretchr/testify/assert"
)

func TestViewerAccessMiddleware(t *testing.T) {
	tests := []struct {
		name       string
		roles      auth.UserRoles
		method     string
		wantStatus int
	}{
		{
			name:       "Viewer GET allowed",
			roles:      auth.UserRoles{auth.UserRoleViewer},
			method:     http.MethodGet,
			wantStatus: http.StatusOK,
		},
		{
			name:       "Viewer HEAD allowed",
			roles:      auth.UserRoles{auth.UserRoleViewer},
			method:     http.MethodHead,
			wantStatus: http.StatusOK,
		},
		{
			name:       "Viewer POST forbidden",
			roles:      auth.UserRoles{auth.UserRoleViewer},
			method:     http.MethodPost,
			wantStatus: http.StatusForbidden,
		},
		{
			name:       "Viewer PUT forbidden",
			roles:      auth.UserRoles{auth.UserRoleViewer},
			method:     http.MethodPut,
			wantStatus: http.StatusForbidden,
		},
		{
			name:       "User POST allowed",
			roles:      auth.UserRoles{auth.UserRoleUser},
			method:     http.MethodPost,
			wantStatus: http.StatusOK,
		},
		{
			name:       "Admin DELETE allowed",
			roles:      auth.UserRoles{auth.UserRoleAdmin},
			method:     http.MethodDelete,
			wantStatus: http.StatusOK,
		},
		{
			name:       "Admin with viewer POST allowed",
			roles:      auth.UserRoles{auth.UserRoleAdmin, auth.UserRoleViewer},
			method:     http.MethodPost,
			wantStatus: http.StatusOK,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			handler := mdw.ViewerAccessMiddleware(
				http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
					w.WriteHeader(http.StatusOK)
				}),
			)

			req := httptest.NewRequest(tt.method, "/resource", nil)
			ctx := context_info.SetContextInfo(req.Context(), context_info.ContextInfo{
				Roles: tt.roles,
			})
			req = req.WithContext(ctx)

			rr := httptest.NewRecorder()
			handler.ServeHTTP(rr, req)

			assert.Equal(t, tt.wantStatus, rr.Code)
		})
	}
}
