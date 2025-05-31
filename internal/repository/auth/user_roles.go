package auth

import (
	"context"
	"fmt"

	"github.com/DACA-Project/daca-api/internal/models"
	"github.com/jackc/pgx/v5/pgtype"
)

// AddUserRole добавляет роль пользователю.
func (r *Repository) AddUserRole(ctx context.Context, userID int32, role models.UserRole) error {
	query := `
		UPDATE users
		SET role_ids = array_append(role_ids, $2)
		WHERE id = $1 AND NOT ($2 = ANY(role_ids));
	`

	_, err := r.pool.Exec(ctx, query, userID, int32(role))
	if err != nil {
		return fmt.Errorf("failed to add role %v to user %d: %w", role, userID, err)
	}

	return nil
}

// RemoveUserRole удаляет роль у пользователя.
func (r *Repository) RemoveUserRole(ctx context.Context, userID int32, role models.UserRole) error {
	query := `
		UPDATE users
		SET role_ids = array_remove(role_ids, $2)
		WHERE id = $1;
	`

	_, err := r.pool.Exec(ctx, query, userID, int32(role))
	if err != nil {
		return fmt.Errorf("failed to remove role %v from user %d: %w", role, userID, err)
	}

	return nil
}

// GetUserRoles получает все роли пользователя по его ID.
func (r *Repository) GetUserRoles(ctx context.Context, userID int32) (models.UserRoles, error) {
	query := `
		SELECT role_ids
		FROM users
		WHERE id = $1;
	`

	var roleArray pgtype.Array[int32]
	err := r.pool.QueryRow(ctx, query, userID).Scan(&roleArray)
	if err != nil {
		return nil, fmt.Errorf("failed to get user roles: %w", err)
	}

	if !roleArray.Valid {
		return models.UserRoles{models.UserRoleUser}, nil
	}

	roles := make(models.UserRoles, len(roleArray.Elements))
	for i, roleID := range roleArray.Elements {
		roles[i] = models.UserRole(roleID)
	}

	return roles, nil
}

// SetUserRoles устанавливает роли пользователя (заменяет все существующие).
func (r *Repository) SetUserRoles(ctx context.Context, userID int32, roles models.UserRoles) error {
	// Convert UserRoles to int32 array
	roleIDs := make([]int32, len(roles))
	for i, role := range roles {
		roleIDs[i] = int32(role)
	}

	// If no roles specified, default to user role.
	if len(roleIDs) == 0 {
		roleIDs = []int32{int32(models.UserRoleUser)}
	}

	query := `
		UPDATE users
		SET role_ids = $2
		WHERE id = $1;
	`

	_, err := r.pool.Exec(ctx, query, userID, pgtype.Array[int32]{Elements: roleIDs, Valid: true})
	if err != nil {
		return fmt.Errorf("failed to set user roles: %w", err)
	}

	return nil
}
