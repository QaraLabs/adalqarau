package auth

import (
	"context"
	"fmt"

	"github.com/DACA-Project/daca-api/internal/models"
	"github.com/jackc/pgx/v5/pgtype"
)

// AddUserRole добавляет роль пользователю, если она ещё не задана.
func (r *Repository) AddUserRole(ctx context.Context, userID int32, role models.UserRole) error {
	const query = `
		UPDATE users
		SET role_ids = array_append(role_ids, $2)
		WHERE id = $1 AND NOT ($2 = ANY(role_ids));
	`

	if _, err := r.pool.Exec(ctx, query, userID, int32(role)); err != nil {
		return fmt.Errorf(
			"auth.AddUserRole: failed to add role %v to user %d: %w",
			role,
			userID,
			err,
		)
	}

	return nil
}

// RemoveUserRole удаляет указанную роль у пользователя.
func (r *Repository) RemoveUserRole(ctx context.Context, userID int32, role models.UserRole) error {
	const query = `
		UPDATE users
		SET role_ids = array_remove(role_ids, $2)
		WHERE id = $1;
	`

	if _, err := r.pool.Exec(ctx, query, userID, int32(role)); err != nil {
		return fmt.Errorf(
			"auth.RemoveUserRole: failed to remove role %v from user %d: %w",
			role,
			userID,
			err,
		)
	}

	return nil
}

// GetUserRoles возвращает список ролей пользователя по ID.
// Если роли не заданы, возвращает [UserRoleUser] по умолчанию.
func (r *Repository) GetUserRoles(ctx context.Context, userID int32) (models.UserRoles, error) {
	const query = `
		SELECT role_ids
		FROM users
		WHERE id = $1;
	`

	var roleArray pgtype.Array[int32]
	if err := r.pool.QueryRow(ctx, query, userID).Scan(&roleArray); err != nil {
		return nil, fmt.Errorf(
			"auth.GetUserRoles: failed to get roles for user %d: %w",
			userID,
			err,
		)
	}

	if !roleArray.Valid {
		return models.UserRoles{models.UserRoleUser}, nil
	}

	roles := make(models.UserRoles, len(roleArray.Elements))
	for i, id := range roleArray.Elements {
		roles[i] = models.UserRole(id)
	}

	return roles, nil
}

// SetUserRoles устанавливает новые роли пользователю (перезаписывает существующие).
func (r *Repository) SetUserRoles(ctx context.Context, userID int32, roles models.UserRoles) error {
	roleIDs := make([]int32, len(roles))
	for i, role := range roles {
		roleIDs[i] = int32(role)
	}

	if len(roleIDs) == 0 {
		roleIDs = []int32{int32(models.UserRoleUser)}
	}

	const query = `
		UPDATE users
		SET role_ids = $2
		WHERE id = $1;
	`

	array := pgtype.Array[int32]{Elements: roleIDs, Valid: true}

	if _, err := r.pool.Exec(ctx, query, userID, array); err != nil {
		return fmt.Errorf("auth.SetUserRoles: failed to set roles for user %d: %w", userID, err)
	}

	return nil
}
