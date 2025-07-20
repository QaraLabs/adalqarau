package middleware

import (
	"context"
	"net/http"
	"strings"

	"github.com/DACA-Project/daca-api/internal/app/auth"
	"github.com/DACA-Project/daca-api/internal/models"
	"github.com/DACA-Project/daca-api/internal/tools"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

func AuthInterceptor(
	validateTokenFunc func(ctx context.Context, token string) (bool, models.User, int64, error),
) grpc.UnaryServerInterceptor {
	publicMethods := map[string]bool{
		"/auth.v1.AuthService/Login":         true,
		"/auth.v1.AuthService/RefreshToken":  true,
		"/auth.v1.AuthService/Register":      true,
		"/auth.v1.AuthService/ValidateToken": true,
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

		valid, user, _, err := validateTokenFunc(ctx, token)
		if err != nil || !valid || user.Username == "" {
			return nil, status.Errorf(codes.Unauthenticated, "invalid or expired token")
		}

		newCtx := context.WithValue(ctx, tools.UserIDContextKey, user.ID)
		newCtx = context.WithValue(newCtx, tools.UsernameContextKey, user.Username)
		newCtx = context.WithValue(newCtx, tools.RegionsContextKey, user.Regions)
		newCtx = context.WithValue(newCtx, tools.NameContextKey, user.Name)
		newCtx = context.WithValue(newCtx, tools.RolesContextKey, user.Roles)

		return handler(newCtx, req)
	}
}

func AuthHTTPInterceptor(next http.Handler, authSvc auth.Service) http.Handler {
	publicRoutes := map[string]bool{
		"/v1/auth/login":    true,
		"/v1/auth/refresh":  true,
		"/v1/auth/register": true,
		"/v1/auth/validate": true,
		"/short_hash":       true,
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

		valid, user, _, err := authSvc.ValidateToken(r.Context(), token)
		if err != nil || !valid || user.Username == "" {
			http.Error(w, "invalid or expired token", http.StatusUnauthorized)
			return
		}

		// Add user info to the context
		ctx := context.WithValue(r.Context(), tools.UserIDContextKey, user.ID)
		ctx = context.WithValue(ctx, tools.UsernameContextKey, user.Username)
		ctx = context.WithValue(ctx, tools.RegionsContextKey, user.Regions)
		ctx = context.WithValue(ctx, tools.NameContextKey, user.Name)
		ctx = context.WithValue(ctx, tools.RolesContextKey, user.Roles)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}
