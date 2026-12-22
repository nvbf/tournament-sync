package users

import (
	"context"
	"sort"

	log "github.com/nvbf/tournament-sync/pkg/cloudlog"
)

type userStore interface {
	Get(ctx context.Context, uid string) (User, error)
	List(ctx context.Context) ([]User, error)
	SetRole(ctx context.Context, uid string, role Role) error
}

type UsersService struct {
	store userStore
}

func NewUsersService(store userStore) *UsersService {
	return &UsersService{store: store}
}

// ListUsers returns all registered accounts, sorted by email.
func (s *UsersService) ListUsers(ctx context.Context, actorUID string) ([]User, error) {
	if _, err := s.manager(ctx, actorUID); err != nil {
		return nil, err
	}

	users, err := s.store.List(ctx)
	if err != nil {
		return nil, err
	}
	sort.Slice(users, func(i, j int) bool { return users[i].Email < users[j].Email })
	return users, nil
}

// SetRole changes the role of a registered account. Nobody can change their
// own role, so an owner cannot accidentally leave the system without one.
func (s *UsersService) SetRole(ctx context.Context, actorUID, targetUID string, role Role) (User, error) {
	if !role.Valid() {
		return User{}, ErrInvalidRole
	}

	actor, err := s.manager(ctx, actorUID)
	if err != nil {
		return User{}, err
	}
	if actorUID == targetUID {
		return User{}, ErrOwnRole
	}

	target, err := s.store.Get(ctx, targetUID)
	if err != nil {
		return User{}, err
	}
	if target.Email == "" {
		return User{}, ErrUserNotFound
	}
	if !canChangeRole(actor.Role, target.Role, role) {
		return User{}, ErrForbidden
	}

	if err := s.store.SetRole(ctx, targetUID, role); err != nil {
		return User{}, err
	}
	log.Info("user role changed", log.Fields{"actor": actorUID, "target": targetUID, "from": target.Role, "to": role})

	target.Role = role
	return target, nil
}

// manager loads the caller and requires them to be an admin or owner. The role
// is read from Firebase rather than the ID token, which can be an hour old, so
// a demotion takes effect at once.
func (s *UsersService) manager(ctx context.Context, uid string) (User, error) {
	actor, err := s.store.Get(ctx, uid)
	if err == ErrUserNotFound {
		return User{}, ErrForbidden
	}
	if err != nil {
		return User{}, err
	}
	if actor.disabled || !actor.Role.canManageUsers() {
		return User{}, ErrForbidden
	}
	return actor, nil
}
