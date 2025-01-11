package middleware

import (
	"context"
	"net/http"
	"strings"

	"github.com/DACA-Project/daca-api/internal/app/auth"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

type contextKey string

const usernameContextKey contextKey = "username"

func AuthInterceptor(validateTokenFunc func(token string) (bool, string, int64, []int32, error)) grpc.UnaryServerInterceptor {
	publicMethods := map[string]bool{
		"/auth.AuthService/Login":                         true,
		"/auth.AuthService/Register":                      true,
		"/auth.AuthService/RefreshToken":                  true,
		"/monitoring.MonitoringService/GetMonitoringInfo": true,
	}

	return func(ctx context.Context, req interface{}, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (interface{}, error) {
		if publicMethods[info.FullMethod] {
			return handler(ctx, req)
		}

		md, ok := metadata.FromIncomingContext(ctx)
		if !ok {
			return nil, status.Errorf(codes.Unauthenticated, "missing metadata")
		}

		authHeader, ok := md["authorization"]
		if !ok || len(authHeader) == 0 {
			return nil, status.Errorf(codes.Unauthenticated, "missing authorization token")
		}

		token := strings.TrimPrefix(authHeader[0], "Bearer ")
		if token == authHeader[0] {
			return nil, status.Errorf(codes.Unauthenticated, "invalid authorization format")
		}

		valid, username, _, regions, err := validateTokenFunc(token)
		_ = regions // TODO: use regions for authorization
		if err != nil || !valid || username == "" {
			return nil, status.Errorf(codes.Unauthenticated, "invalid or expired token")
		}

		newCtx := context.WithValue(ctx, usernameContextKey, username)

		return handler(newCtx, req)
	}
}

func AuthHTTPInterceptor(next http.Handler, authSvc auth.Service) http.Handler {
	publicRoutes := map[string]bool{
		"/v1/auth/login":    true,
		"/v1/auth/register": true,
		"/v1/auth/refresh":  true,
		"/monitoring":       true,
	}

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if publicRoutes[r.URL.Path] {
			next.ServeHTTP(w, r)
			return
		}

		authHeader := r.Header.Get("Authorization")
		if authHeader == "" {
			http.Error(w, "missing authorization token", http.StatusUnauthorized)
			return
		}

		if !strings.HasPrefix(authHeader, "Bearer ") {
			http.Error(w, "invalid authorization format", http.StatusUnauthorized)
			return
		}

		token := strings.TrimPrefix(authHeader, "Bearer ")

		valid, username, _, roles, err := authSvc.ValidateToken(token)
		_ = roles // TODO: use roles for authorization
		if err != nil || !valid || username == "" {
			http.Error(w, "invalid or expired token", http.StatusUnauthorized)
			return
		}

		ctx := context.WithValue(r.Context(), usernameContextKey, username)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}
