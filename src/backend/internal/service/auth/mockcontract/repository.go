package mockcontract

import (
	"context"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/auth"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/region"
)

// Repository captures the domain-level persistence seam used by auth service tests.
type Repository interface {
	GetUser(ctx context.Context, username, passwordHash string) (auth.User, error)
	GetUserByUsername(ctx context.Context, username string) (auth.User, error)
	GetAllUsers(ctx context.Context) ([]auth.User, error)
	SearchUsers(ctx context.Context, search string, role auth.UserRole) ([]auth.User, error)
	UserExists(ctx context.Context, username string) (bool, error)
	CreateUser(ctx context.Context, user auth.User) error
	SetUserRoles(ctx context.Context, userID int32, roles auth.UserRoles) error
	UpdateUserRegions(ctx context.Context, userID int32, regions region.Regions) error
	UpdateUserPassword(ctx context.Context, userID int32, passwordHash string) error
	UpdateUserName(ctx context.Context, userID int32, name string) error
	DeleteUser(ctx context.Context, userID int32) error
}
