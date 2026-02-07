package middleware

import (
	"context"
	"fmt"
	"net/http"
	"strings"

	"github.com/DACA-Project/daca/src/backend/internal/tools/context_info"

	"github.com/DACA-Project/daca/src/backend/internal/model/auth"

	authservice "github.com/DACA-Project/daca/src/backend/internal/service/auth"
	"github.com/DACA-Project/daca/src/backend/internal/tools/human_error"
	"github.com/DACA-Project/daca/src/backend/internal/tools/logger"
	"google.golang.org/grpc"
	"google.golang.org/grpc/metadata"
)

func AuthInterceptor(
	validateTokenFunc func(ctx context.Context, token string) (bool, auth.User, int64, error),
) grpc.UnaryServerInterceptor {
	const op = "AuthInterceptor"

	publicMethods := map[string]bool{
		"/auth.v1.AuthService/Login":         true,
		"/auth.v1.AuthService/RefreshToken":  true,
		"/auth.v1.AuthService/Register":      false,
		"/auth.v1.AuthService/ValidateToken": true,
	}

	return func(ctx context.Context, req interface{}, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (interface{}, error) {
		if publicMethods[info.FullMethod] {
			return handler(ctx, req)
		}

		md, ok := metadata.FromIncomingContext(ctx)
		if !ok {
			return nil, human_error.Unauthorized(
				fmt.Errorf("%s: missing metadata", op),
				"Отсутствует авторизация",
			)
		}

		authHeader, ok := md["authorization"]
		if !ok || len(authHeader) == 0 {
			return nil, human_error.Unauthorized(
				fmt.Errorf("%s: missing authorization header", op),
				"Отсутствует токен авторизации",
			)
		}

		token := strings.TrimPrefix(authHeader[0], "Bearer ")
		if token == authHeader[0] {
			return nil, human_error.Unauthorized(
				fmt.Errorf("%s: invalid authorization format", op),
				"Неверный формат авторизации",
			)
		}

		valid, user, _, err := validateTokenFunc(ctx, token)
		if err != nil || !valid || user.Username == "" {
			return nil, human_error.Unauthorized(
				fmt.Errorf("%s: %w", op, err),
				"Неверный или истекший токен",
			)
		}

		newCtx := context.WithValue(ctx, context_info.UserIDContextKey, user.ID)
		newCtx = context.WithValue(newCtx, context_info.UsernameContextKey, user.Username)
		newCtx = context.WithValue(newCtx, context_info.RegionsContextKey, user.Regions)
		newCtx = context.WithValue(newCtx, context_info.NameContextKey, user.Name)
		newCtx = context.WithValue(newCtx, context_info.RolesContextKey, user.Roles)

		return handler(newCtx, req)
	}
}

func AuthHTTPInterceptor(next http.Handler, authSvc *authservice.Service) http.Handler {
	const op = "AuthHTTPInterceptor"

	publicRoutes := map[string]bool{
		"/v1/auth/login":    true,
		"/v1/auth/refresh":  true,
		"/v1/auth/register": false,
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
			human_error.SetHTTPError(
				w,
				human_error.Unauthorized(
					fmt.Errorf("%s: missing authorization header", op),
					"Отсутствует токен авторизации",
				),
			)
			return
		}

		if !strings.HasPrefix(authHeader, "Bearer ") {
			human_error.SetHTTPError(
				w,
				human_error.Unauthorized(
					fmt.Errorf("%s: invalid authorization format", op),
					"Неверный формат авторизации",
				),
			)
			return
		}

		token := strings.TrimPrefix(authHeader, "Bearer ")

		valid, user, _, err := authSvc.ValidateToken(r.Context(), token)
		if err != nil || !valid || user.Username == "" {
			human_error.SetHTTPError(
				w,
				human_error.Unauthorized(
					fmt.Errorf("%s: %w", op, err),
					"Неверный или истекший токен",
				),
			)
			return
		}

		logger.Infof(
			r.Context(),
			"[AUTH] Authenticated user: %s (ID: %d), roles: %v",
			user.Username,
			user.ID,
			user.Roles.Strings())

		// Add user info to the context
		ctx := context.WithValue(r.Context(), context_info.UserIDContextKey, user.ID)
		ctx = context.WithValue(ctx, context_info.UsernameContextKey, user.Username)
		ctx = context.WithValue(ctx, context_info.RegionsContextKey, user.Regions)
		ctx = context.WithValue(ctx, context_info.NameContextKey, user.Name)
		ctx = context.WithValue(ctx, context_info.RolesContextKey, user.Roles)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}
