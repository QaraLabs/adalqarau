package auth

import (
	"context"
	"time"

	"github.com/DACA-Project/daca-api/internal/models"
	"github.com/DACA-Project/daca-api/internal/tools"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (s *Service) Register(ctx context.Context, user models.User) (models.Token, error) {
	// Check if the current user has admin privileges to register new users
	contextInfo, err := tools.GetContextInfo(ctx)
	if err != nil {
		// If no context info, this might be a bootstrap scenario (first admin user)
		// For now, we'll require admin privileges for all registrations
		// In a real system, you might want to allow the first user registration
		// or have a special bootstrap endpoint
		return models.Token{}, status.Errorf(
			codes.PermissionDenied,
			"Registration requires administrator privileges",
		)
	}

	if !contextInfo.Roles.IsAdmin() {
		return models.Token{}, status.Errorf(
			codes.PermissionDenied,
			"Only administrators can register new users",
		)
	}

	if user.Username == "" || user.Password == "" {
		return models.Token{}, status.Errorf(
			codes.InvalidArgument,
			"Username and password are required",
		)
	}

	if len(user.Regions) == 0 {
		return models.Token{}, status.Errorf(
			codes.InvalidArgument,
			"At least one region is required",
		)
	}
	if user.Name == "" {
		return models.Token{}, status.Errorf(codes.InvalidArgument, "Name is required")
	}
	exists, err := s.repo.UserExists(ctx, user.Username)
	if err != nil {
		return models.Token{}, err
	}
	if exists {
		return models.Token{}, models.ErrUserAlreadyExists
	}

	passwordHash, err := getPasswordHash(user.Password, s.secretKey)
	if err != nil {
		return models.Token{}, err
	}

	user.Password = passwordHash

	// If no roles specified for the new user, assign default user role
	if len(user.Roles) == 0 {
		user.Roles = models.UserRoles{models.UserRoleUser}
	}

	// Check if the requesting user is trying to assign admin roles
	// Only admins can assign admin roles
	if user.Roles.HasRole(models.UserRoleAdmin) && !contextInfo.Roles.IsAdmin() {
		return models.Token{}, status.Errorf(
			codes.PermissionDenied,
			"Only administrators can assign administrator privileges",
		)
	}

	if err = s.repo.CreateUser(ctx, user); err != nil {
		return models.Token{}, err
	}

	accessToken, err := s.generateJWT(user, time.Second*jwtAliveTime)
	if err != nil {
		return models.Token{}, err
	}

	refreshToken, err := s.generateJWT(user, time.Second*refreshTokenExpiry)
	if err != nil {
		return models.Token{}, err
	}

	token := models.Token{}
	token.AccessToken = accessToken
	token.RefreshToken = refreshToken
	token.ExpiresIn = jwtAliveTime

	return token, nil
}
