//nolint:errcheck
package auth_test

import (
	"context"
	"fmt"
	"strings"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/auth"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/region"
	"github.com/QaraLabs/adalqarau/src/backend/internal/service/auth/mocks"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/samber/lo"
)

type repositoryDB struct {
	repo *mocks.RepositoryMock
}

func newRepositoryDB(repo *mocks.RepositoryMock) repositoryDB {
	return repositoryDB{repo: repo}
}

func (db repositoryDB) Exec(
	ctx context.Context,
	query string,
	args ...interface{},
) (pgconn.CommandTag, error) {
	switch {
	case strings.Contains(query, "INSERT INTO users"):
		user := auth.User{
			Username: args[0].(string),
			Password: args[1].(string),
			Regions:  region.FromInt32s(args[2].([]int32)),
			Roles:    rolesFromArg(args[4]),
		}
		if name, ok := args[3].(*string); ok && name != nil {
			user.Name = *name
		}
		err := db.repo.CreateUser(ctx, user)
		return pgconn.NewCommandTag("INSERT 0 1"), err
	case strings.Contains(query, "DELETE FROM users"):
		err := db.repo.DeleteUser(ctx, args[0].(int32))
		return pgconn.NewCommandTag("DELETE 1"), err
	case strings.Contains(query, "SET password"):
		err := db.repo.UpdateUserPassword(ctx, args[1].(int32), args[0].(string))
		return pgconn.NewCommandTag("UPDATE 1"), err
	case strings.Contains(query, "SET region_id"):
		err := db.repo.UpdateUserRegions(ctx, args[1].(int32), region.FromInt32s(args[0].([]int32)))
		return pgconn.NewCommandTag("UPDATE 1"), err
	case strings.Contains(query, "SET name"):
		name := ""
		if namePtr, ok := args[0].(*string); ok && namePtr != nil {
			name = *namePtr
		}
		err := db.repo.UpdateUserName(ctx, args[1].(int32), name)
		return pgconn.NewCommandTag("UPDATE 1"), err
	case strings.Contains(query, "SET role_ids"):
		err := db.repo.SetUserRoles(ctx, args[1].(int32), rolesFromArg(args[0]))
		return pgconn.NewCommandTag("UPDATE 1"), err
	default:
		return pgconn.CommandTag{}, fmt.Errorf("unexpected exec query: %s", query)
	}
}

func (db repositoryDB) Query(
	ctx context.Context,
	query string,
	args ...interface{},
) (pgx.Rows, error) {
	switch {
	case strings.Contains(query, "ORDER BY id") && strings.Contains(query, "WHERE"):
		users, err := db.repo.SearchUsers(ctx, args[0].(string), auth.UserRole(args[1].(int32)))
		if err != nil {
			return nil, err
		}
		return &userRows{users: users}, nil
	case strings.Contains(query, "ORDER BY id"):
		users, err := db.repo.GetAllUsers(ctx)
		if err != nil {
			return nil, err
		}
		return &userRows{users: users}, nil
	default:
		return nil, fmt.Errorf("unexpected query: %s", query)
	}
}

func (db repositoryDB) QueryRow(ctx context.Context, query string, args ...interface{}) pgx.Row {
	switch {
	case strings.Contains(query, "SELECT EXISTS"):
		exists, err := db.repo.UserExists(ctx, args[0].(string))
		return singleRow{values: []interface{}{exists}, err: err}
	case strings.Contains(query, "WHERE username = $1"):
		user, err := db.repo.GetUserByUsername(ctx, args[0].(string))
		return userRow(user, err)
	default:
		return singleRow{err: fmt.Errorf("unexpected query row: %s", query)}
	}
}

type singleRow struct {
	values []interface{}
	err    error
}

func userRow(user auth.User, err error) singleRow {
	return singleRow{
		values: []interface{}{
			user.ID,
			user.Username,
			user.Password,
			user.Provider,
			lo.EmptyableToPtr(user.GoogleSub),
			lo.EmptyableToPtr(user.GoogleEmail),
			user.Regions.ToInt32s(),
			&user.Name,
			rolesToInt32s(user.Roles),
			telegramID(user.TelegramConnected),
		},
		err: err,
	}
}

func (r singleRow) Scan(dest ...interface{}) error {
	if r.err != nil {
		return r.err
	}
	for i, value := range r.values {
		assignScanValue(dest[i], value)
	}
	return nil
}

type userRows struct {
	users []auth.User
	index int
}

func (r *userRows) Close() {}

func (r *userRows) Err() error {
	return nil
}

func (r *userRows) CommandTag() pgconn.CommandTag {
	return pgconn.NewCommandTag(fmt.Sprintf("SELECT %d", len(r.users)))
}

func (r *userRows) FieldDescriptions() []pgconn.FieldDescription {
	return nil
}

func (r *userRows) Next() bool {
	if r.index >= len(r.users) {
		return false
	}
	r.index++
	return true
}

func (r *userRows) Scan(dest ...interface{}) error {
	user := r.users[r.index-1]
	values := []interface{}{
		user.ID,
		user.Username,
		user.Password,
		user.Provider,
		lo.EmptyableToPtr(user.GoogleSub),
		lo.EmptyableToPtr(user.GoogleEmail),
		user.Regions.ToInt32s(),
		&user.Name,
		rolesToInt32s(user.Roles),
		telegramID(user.TelegramConnected),
	}
	for i, value := range values {
		assignScanValue(dest[i], value)
	}
	return nil
}

func (r *userRows) Values() ([]interface{}, error) {
	return nil, nil
}

func (r *userRows) RawValues() [][]byte {
	return nil
}

func (r *userRows) Conn() *pgx.Conn {
	return nil
}

func assignScanValue(dest interface{}, value interface{}) {
	switch target := dest.(type) {
	case *int32:
		*target = value.(int32)
	case *string:
		*target = value.(string)
	case **string:
		*target = value.(*string)
	case *[]int32:
		*target = value.([]int32)
	case **int64:
		*target = value.(*int64)
	case *bool:
		*target = value.(bool)
	default:
		panic(fmt.Sprintf("unsupported scan target %T", dest))
	}
}

func rolesFromArg(value interface{}) auth.UserRoles {
	roleIDs := value.([]int32)
	roles := make(auth.UserRoles, len(roleIDs))
	for i, roleID := range roleIDs {
		roles[i] = auth.UserRole(roleID)
	}
	return roles
}

func rolesToInt32s(roles auth.UserRoles) []int32 {
	roleIDs := make([]int32, len(roles))
	for i, role := range roles {
		roleIDs[i] = int32(role)
	}
	return roleIDs
}

func telegramID(connected bool) *int64 {
	if !connected {
		return nil
	}
	id := int64(1)
	return &id
}

var _ pgx.Rows = (*userRows)(nil)
var _ pgx.Row = singleRow{}
