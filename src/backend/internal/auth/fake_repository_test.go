package auth_test

import (
	"cmp"
	"context"
	"slices"
	"strings"
	"sync"

	authmodel "github.com/QaraLabs/adalqarau/src/backend/internal/model/auth"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/region"
)

// fakeRepository is an in-memory users table that answers like Store: unknown
// usernames and deletes report ErrUserNotFound, updates of an unknown ID change
// nothing, and search matches a case-insensitive substring of the username or
// name. A fail field makes that kind of operation return its error.
type fakeRepository struct {
	mu    sync.Mutex
	users []authmodel.User

	failLookup error
	failList   error
	failSearch error
	failWrite  error
}

func newFakeRepository(users ...authmodel.User) *fakeRepository {
	repo := &fakeRepository{users: slices.Clone(users)}
	slices.SortFunc(repo.users, func(a, b authmodel.User) int { return cmp.Compare(a.ID, b.ID) })
	return repo
}

// user returns the stored row, so a test states what a use case changed rather
// than which repository calls it made.
func (r *fakeRepository) user(username string) (authmodel.User, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	index := slices.IndexFunc(r.users, func(user authmodel.User) bool { return user.Username == username })
	if index < 0 {
		return authmodel.User{}, false
	}
	return r.users[index], true
}

func (r *fakeRepository) GetUserByUsername(_ context.Context, username string) (authmodel.User, error) {
	if r.failLookup != nil {
		return authmodel.User{}, r.failLookup
	}
	user, found := r.user(username)
	if !found {
		return authmodel.User{}, authmodel.ErrUserNotFound
	}
	return user, nil
}

func (r *fakeRepository) GetAllUsers(context.Context) ([]authmodel.User, error) {
	if r.failList != nil {
		return nil, r.failList
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	return slices.Clone(r.users), nil
}

func (r *fakeRepository) SearchUsers(_ context.Context, search string, role authmodel.UserRole) ([]authmodel.User, error) {
	if r.failSearch != nil {
		return nil, r.failSearch
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	search = strings.ToLower(search)
	matches := make([]authmodel.User, 0, len(r.users))
	for _, user := range r.users {
		matchesText := strings.Contains(strings.ToLower(user.Username), search) ||
			strings.Contains(strings.ToLower(user.Name), search)
		if matchesText && (role == authmodel.UserRoleUnspecified || user.Roles.HasRole(role)) {
			matches = append(matches, user)
		}
	}
	return matches, nil
}

func (r *fakeRepository) SetUserRoles(_ context.Context, id int32, roles authmodel.UserRoles) error {
	return r.update(id, func(user *authmodel.User) { user.Roles = slices.Clone(roles) })
}

func (r *fakeRepository) UpdateUserRegions(_ context.Context, id int32, regions region.Regions) error {
	return r.update(id, func(user *authmodel.User) { user.Regions = slices.Clone(regions) })
}

func (r *fakeRepository) UpdateUserName(_ context.Context, id int32, name string) error {
	return r.update(id, func(user *authmodel.User) { user.Name = name })
}

func (r *fakeRepository) update(id int32, apply func(*authmodel.User)) error {
	if r.failWrite != nil {
		return r.failWrite
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	for index := range r.users {
		if r.users[index].ID == id {
			apply(&r.users[index])
		}
	}
	return nil
}

func (r *fakeRepository) DeleteUser(_ context.Context, id int32) error {
	if r.failWrite != nil {
		return r.failWrite
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	index := slices.IndexFunc(r.users, func(user authmodel.User) bool { return user.ID == id })
	if index < 0 {
		return authmodel.ErrUserNotFound
	}
	r.users = slices.Delete(r.users, index, index+1)
	return nil
}
