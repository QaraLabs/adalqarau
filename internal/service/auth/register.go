package auth

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/DACA-Project/daca-api/internal/tools/context_info"

	"github.com/DACA-Project/daca-api/internal/model/auth"
	"github.com/DACA-Project/daca-api/internal/tools/human_error"
	"github.com/DACA-Project/daca-api/internal/tools/password"
)

func (s *Service) Register(ctx context.Context, user auth.User) (auth.Token, error) {
	const op = "Service.Register"

	// Check if the current user has admin privileges to register new users
	contextInfo, err := context_info.GetContextInfo(ctx)
	if err != nil {
		// If no context info, this might be a bootstrap scenario (first admin user)
		// For now, we'll require admin privileges for all registrations
		// In a real system, you might want to allow the first user registration
		// or have a special bootstrap endpoint
		return auth.Token{}, human_error.AccessDenied(
			err,
			"Доступ запрещен: требуется администраторские права",
		)
	}

	if !contextInfo.Roles.IsAdmin() {
		return auth.Token{}, human_error.AccessDenied(
			err,
			"Доступ запрещен: требуется администраторские права",
		)
	}

	if user.Username == "" || user.Password == "" {
		return auth.Token{}, human_error.BadRequest(
			fmt.Errorf("%s: username and password are required", op),
			"Имя пользователя и пароль обязательны",
		)
	}

	// Validate username length
	const (
		minUsernameLength = 3
		maxUsernameLength = 255
		minPasswordLength = 12
	)

	username := strings.TrimSpace(user.Username)
	if len(username) < minUsernameLength || len(username) > maxUsernameLength {
		return auth.Token{}, human_error.BadRequest(
			fmt.Errorf("%s: invalid username length", op),
			fmt.Sprintf(
				"Имя пользователя должно содержать от %d до %d символов",
				minUsernameLength,
				maxUsernameLength,
			),
		)
	}

	// Validate name length
	const maxNameLength = 512
	if len(user.Name) > maxNameLength {
		return auth.Token{}, human_error.BadRequest(
			fmt.Errorf("%s: name too long", op),
			fmt.Sprintf("Имя не должно превышать %d символов", maxNameLength),
		)
	}

	// Validate password length
	if len(strings.TrimSpace(user.Password)) < minPasswordLength {
		return auth.Token{}, human_error.BadRequest(
			fmt.Errorf("%s: password too short", op),
			"Пароль должен содержать минимум 12 символов",
		)
	}

	if len(user.Regions) == 0 {
		return auth.Token{}, human_error.BadRequest(
			fmt.Errorf("%s: at least one region is required", op),
			"Необходима хотя бы одна область",
		)
	}
	if user.Name == "" {
		return auth.Token{}, human_error.BadRequest(
			fmt.Errorf("%s: name is required", op),
			"Имя обязательно",
		)
	}
	exists, err := s.repo.UserExists(ctx, user.Username)
	if err != nil {
		return auth.Token{}, fmt.Errorf("%s: %w", op, err)
	}
	if exists {
		return auth.Token{}, human_error.AlreadyExists(
			fmt.Errorf("%s: user already exists", op),
			"Пользователь с таким именем уже существует",
		)
	}

	// Новые пользователи всегда используют bcrypt
	passwordHash, err := password.HashPasswordBcrypt(user.Password)
	if err != nil {
		return auth.Token{}, fmt.Errorf("%s: %w", op, err)
	}

	user.Password = passwordHash

	// If no roles specified for the new user, assign default user role
	if len(user.Roles) == 0 {
		user.Roles = auth.UserRoles{auth.UserRoleUser}
	}

	// Check if the requesting user is trying to assign admin roles
	// Only admins can assign admin roles
	if user.Roles.HasRole(auth.UserRoleAdmin) && !contextInfo.Roles.IsAdmin() {
		return auth.Token{}, human_error.AccessDenied(
			fmt.Errorf("%s: user trying to assign admin role without permissions", op),
			"Доступ запрещен: требуется администраторские права",
		)
	}

	if err = s.repo.CreateUser(ctx, user); err != nil {
		return auth.Token{}, fmt.Errorf("%s: %w", op, err)
	}

	accessToken, err := s.generateJWT(user, time.Second*jwtAliveTime)
	if err != nil {
		return auth.Token{}, fmt.Errorf("%s: %w", op, err)
	}

	refreshToken, err := s.generateJWT(user, time.Second*refreshTokenExpiry)
	if err != nil {
		return auth.Token{}, fmt.Errorf("%s: %w", op, err)
	}

	token := auth.Token{}
	token.AccessToken = accessToken
	token.RefreshToken = refreshToken
	token.ExpiresIn = jwtAliveTime

	return token, nil
}
