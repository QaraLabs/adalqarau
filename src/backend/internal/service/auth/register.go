package auth

import (
	"context"
	"fmt"
	"strings"
	"time"

	context_info "github.com/QaraLabs/adalqarau/src/backend/internal/tools/context_info"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/auth"
	human_error "github.com/QaraLabs/adalqarau/src/backend/internal/tools/human_error"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/password"
)

func (s *Service) Register(ctx context.Context, user auth.User) (auth.Token, error) {
	const op = "auth.Service.Register"

	// Verify admin privileges
	contextInfo, err := s.verifyAdminPrivileges(ctx)
	if err != nil {
		return auth.Token{}, err
	}

	// Validate user input
	err = validateRegistrationInput(user, op)
	if err != nil {
		return auth.Token{}, err
	}

	// Check if user already exists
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

	// Hash password
	passwordHash, err := password.HashPasswordBcrypt(user.Password)
	if err != nil {
		return auth.Token{}, fmt.Errorf("%s: %w", op, err)
	}
	user.Password = passwordHash

	// Set default role if none specified
	if len(user.Roles) == 0 {
		user.Roles = auth.UserRoles{auth.UserRoleUser}
	}

	// Verify admin role assignment permissions
	if user.Roles.HasRole(auth.UserRoleAdmin) && !contextInfo.Roles.IsAdmin() {
		return auth.Token{}, human_error.AccessDenied(
			fmt.Errorf("%s: user trying to assign admin role without permissions", op),
			"Доступ запрещен: требуется администраторские права",
		)
	}

	// Create user
	if err = s.repo.CreateUser(ctx, user); err != nil {
		return auth.Token{}, fmt.Errorf("%s: %w", op, err)
	}

	createdUser, err := s.repo.GetUserByUsername(ctx, user.Username)
	if err != nil {
		return auth.Token{}, fmt.Errorf("%s: fetch created user: %w", op, err)
	}

	// Generate tokens
	return s.generateTokenPair(ctx, createdUser, op)
}

func (s *Service) verifyAdminPrivileges(ctx context.Context) (*context_info.ContextInfo, error) {
	contextInfo, err := context_info.GetContextInfo(ctx)
	if err != nil {
		return nil, human_error.AccessDenied(
			err,
			"Доступ запрещен: требуется администраторские права",
		)
	}

	if !contextInfo.Roles.IsAdmin() {
		return nil, human_error.AccessDenied(
			err,
			"Доступ запрещен: требуется администраторские права",
		)
	}

	return contextInfo, nil
}

func validateRegistrationInput(user auth.User, operation string) error {
	if user.Username == "" || user.Password == "" {
		return human_error.BadRequest(
			fmt.Errorf("%s: username and password are required", operation),
			"Имя пользователя и пароль обязательны",
		)
	}

	const (
		minUsernameLength = 3
		maxUsernameLength = 255
		minPasswordLength = 12
		maxNameLength     = 512
	)

	username := strings.TrimSpace(user.Username)
	if len(username) < minUsernameLength || len(username) > maxUsernameLength {
		return human_error.BadRequest(
			fmt.Errorf("%s: invalid username length", operation),
			fmt.Sprintf(
				"Имя пользователя должно содержать от %d до %d символов",
				minUsernameLength,
				maxUsernameLength,
			),
		)
	}

	if len(user.Name) > maxNameLength {
		return human_error.BadRequest(
			fmt.Errorf("%s: name too long", operation),
			fmt.Sprintf("Имя не должно превышать %d символов", maxNameLength),
		)
	}

	if len(strings.TrimSpace(user.Password)) < minPasswordLength {
		return human_error.BadRequest(
			fmt.Errorf("%s: password too short", operation),
			"Пароль должен содержать минимум 12 символов",
		)
	}

	if len(user.Regions) == 0 {
		return human_error.BadRequest(
			fmt.Errorf("%s: at least one region is required", operation),
			"Необходима хотя бы одна область",
		)
	}

	if user.Name == "" {
		return human_error.BadRequest(
			fmt.Errorf("%s: name is required", operation),
			"Имя обязательно",
		)
	}

	return nil
}

func (s *Service) generateTokenPair(
	ctx context.Context,
	user auth.User,
	operation string,
) (auth.Token, error) {
	accessToken, err := s.generateJWT(user, accessTokenTTL)
	if err != nil {
		return auth.Token{}, fmt.Errorf("%s: %w", operation, err)
	}

	refreshToken, err := s.generateRefreshJWT(user, refreshTokenTTL)
	if err != nil {
		return auth.Token{}, fmt.Errorf("%s: %w", operation, err)
	}

	if s.tokenBlacklist != nil {
		if err = s.tokenBlacklist.StoreRefreshToken(
			ctx,
			int64(user.ID),
			refreshToken,
			false,
			time.Now().Add(refreshTokenTTL),
		); err != nil {
			return auth.Token{}, fmt.Errorf(
				"%s: persist refresh token: %w",
				operation,
				err,
			)
		}
	}

	return auth.Token{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		ExpiresIn:    int64(accessTokenTTL.Seconds()),
	}, nil
}
