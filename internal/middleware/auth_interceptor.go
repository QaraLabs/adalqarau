package middleware

import (
	"context"
	"fmt"
	"net/http"
	"strings"

	"github.com/DACA-Project/daca-api/internal/model/auth"

	auth_service "github.com/DACA-Project/daca-api/internal/service/auth"
	"github.com/DACA-Project/daca-api/internal/tools/contextinfo"
	"github.com/DACA-Project/daca-api/internal/tools/human_error"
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
		"/auth.v1.AuthService/Register":      true,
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
				fmt.Errorf("%s: invalid token: %w", op, err),
				"Неверный или истекший токен",
			)
		}

		newCtx := context.WithValue(ctx, contextinfo.UserIDContextKey, user.ID)
		newCtx = context.WithValue(newCtx, contextinfo.UsernameContextKey, user.Username)
		newCtx = context.WithValue(newCtx, contextinfo.RegionsContextKey, user.Regions)
		newCtx = context.WithValue(newCtx, contextinfo.NameContextKey, user.Name)
		newCtx = context.WithValue(newCtx, contextinfo.RolesContextKey, user.Roles)

		return handler(newCtx, req)
	}
}

func AuthHTTPInterceptor(next http.Handler, authSvc *auth_service.Service) http.Handler {
	const op = "AuthHTTPInterceptor"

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
					fmt.Errorf("%s: invalid token: %w", op, err),
					"Неверный или истекший токен",
				),
			)
			return
		}

		// Add user info to the context
		ctx := context.WithValue(r.Context(), contextinfo.UserIDContextKey, user.ID)
		ctx = context.WithValue(ctx, contextinfo.UsernameContextKey, user.Username)
		ctx = context.WithValue(ctx, contextinfo.RegionsContextKey, user.Regions)
		ctx = context.WithValue(ctx, contextinfo.NameContextKey, user.Name)
		ctx = context.WithValue(ctx, contextinfo.RolesContextKey, user.Roles)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}
