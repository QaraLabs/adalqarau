package auth

import (
	"context"
	"fmt"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/auth"

	"github.com/jackc/pgx/v5/pgtype"
)

// AddUserRole добавляет роль пользователю, если она ещё не задана.
func (r *Repository) AddUserRole(ctx context.Context, userID int32, role auth.UserRole) error {
	const op = "Repository.AddUserRole"

	const query = `
		UPDATE users
		SET role_ids = array_append(role_ids, $2)
		WHERE id = $1 AND NOT ($2 = ANY(role_ids));
	`

	if _, err := r.pool.Exec(ctx, query, userID, int32(role)); err != nil {
		return fmt.Errorf("%s: failed to add role %v to user %d: %w", op, role, userID, err)
	}

	return nil
}

// RemoveUserRole удаляет указанную роль у пользователя.
func (r *Repository) RemoveUserRole(ctx context.Context, userID int32, role auth.UserRole) error {
	const op = "Repository.RemoveUserRole"

	const query = `
		UPDATE users
		SET role_ids = array_remove(role_ids, $2)
		WHERE id = $1;
	`

	if _, err := r.pool.Exec(ctx, query, userID, int32(role)); err != nil {
		return fmt.Errorf("%s: failed to remove role %v from user %d: %w", op, role, userID, err)
	}

	return nil
}

// GetUserRoles возвращает список ролей пользователя по ID.
// Если роли не заданы, возвращает [UserRoleUser] по умолчанию.
func (r *Repository) GetUserRoles(ctx context.Context, userID int32) (auth.UserRoles, error) {
	const op = "Repository.GetUserRoles"

	const query = `
		SELECT role_ids
		FROM users
		WHERE id = $1;
	`

	var roleArray pgtype.Array[int32]
	if err := r.pool.QueryRow(ctx, query, userID).Scan(&roleArray); err != nil {
		return nil, fmt.Errorf("%s: failed to get roles for user %d: %w", op, userID, err)
	}

	if !roleArray.Valid {
		return auth.UserRoles{auth.UserRoleUser}, nil
	}

	roles := make(auth.UserRoles, len(roleArray.Elements))
	for i, id := range roleArray.Elements {
		roles[i] = auth.UserRole(id)
	}

	return roles, nil
}

// SetUserRoles устанавливает новые роли пользователю (перезаписывает существующие).
func (r *Repository) SetUserRoles(ctx context.Context, userID int32, roles auth.UserRoles) error {
	const op = "Repository.SetUserRoles"

	roleIDs := make([]int32, len(roles))
	for i, role := range roles {
		roleIDs[i] = int32(role)
	}

	if len(roleIDs) == 0 {
		roleIDs = []int32{int32(auth.UserRoleUser)}
	}

	const query = `
		UPDATE users
		SET role_ids = $2
		WHERE id = $1;
	`

	array := pgtype.Array[int32]{
		Elements: roleIDs,
		Dims:     []pgtype.ArrayDimension{{Length: int32(len(roleIDs)), LowerBound: 1}},
		Valid:    true,
	}

	if _, err := r.pool.Exec(ctx, query, userID, array); err != nil {
		return fmt.Errorf("%s: failed to set roles for user %d: %w", op, userID, err)
	}

	return nil
}
