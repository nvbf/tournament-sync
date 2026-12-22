package users

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	auth "firebase.google.com/go/v4/auth"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

type fakeStore map[string]User

func (s fakeStore) Get(_ context.Context, uid string) (User, error) {
	user, ok := s[uid]
	if !ok {
		return User{}, ErrUserNotFound
	}
	return user, nil
}

func (s fakeStore) List(context.Context) ([]User, error) {
	users := []User{}
	for _, user := range s {
		if user.Email != "" {
			users = append(users, user)
		}
	}
	return users, nil
}

func (s fakeStore) SetRole(_ context.Context, uid string, role Role) error {
	user := s[uid]
	user.Role = role
	s[uid] = user
	return nil
}

func newStore() fakeStore {
	return fakeStore{
		"owner":     {UID: "owner", Email: "owner@x.no", Role: RoleOwner},
		"owner2":    {UID: "owner2", Email: "owner2@x.no", Role: RoleOwner},
		"admin":     {UID: "admin", Email: "admin@x.no", Role: RoleAdmin},
		"admin2":    {UID: "admin2", Email: "admin2@x.no", Role: RoleAdmin},
		"user":      {UID: "user", Email: "user@x.no", Role: RoleUser},
		"disabled":  {UID: "disabled", Email: "disabled@x.no", Role: RoleOwner, disabled: true},
		"anonymous": {UID: "anonymous", Role: RoleUser},
	}
}

func TestSetRole(t *testing.T) {
	tests := []struct {
		actor, target string
		role          Role
		want          error
	}{
		{"owner", "user", RoleAdmin, nil},
		{"owner", "user", RoleOwner, nil},
		{"owner", "admin", RoleOwner, nil},
		{"owner", "admin", RoleUser, nil},
		{"owner", "owner2", RoleAdmin, nil},
		{"owner", "owner2", RoleUser, nil},
		{"admin", "user", RoleAdmin, nil},
		{"admin", "admin2", RoleUser, nil},
		{"admin", "user", RoleOwner, ErrForbidden},
		{"admin", "admin2", RoleOwner, ErrForbidden},
		{"admin", "owner", RoleAdmin, ErrForbidden},
		{"admin", "owner", RoleUser, ErrForbidden},
		{"user", "admin", RoleUser, ErrForbidden},
		{"user", "user", RoleOwner, ErrForbidden},
		{"anonymous", "user", RoleAdmin, ErrForbidden},
		{"disabled", "user", RoleAdmin, ErrForbidden},
		{"missing", "user", RoleAdmin, ErrForbidden},
		{"owner", "owner", RoleUser, ErrOwnRole},
		{"admin", "admin", RoleOwner, ErrOwnRole},
		{"owner", "anonymous", RoleAdmin, ErrUserNotFound},
		{"owner", "missing", RoleAdmin, ErrUserNotFound},
		{"owner", "user", "superuser", ErrInvalidRole},
	}
	for _, tt := range tests {
		t.Run(tt.actor+" sets "+tt.target+" to "+string(tt.role), func(t *testing.T) {
			store := newStore()
			before := store[tt.target].Role
			_, err := NewUsersService(store).SetRole(context.Background(), tt.actor, tt.target, tt.role)
			assert.ErrorIs(t, err, tt.want)
			if tt.want == nil {
				assert.Equal(t, tt.role, store[tt.target].Role)
			} else {
				assert.Equal(t, before, store[tt.target].Role)
			}
		})
	}
}

func TestListUsers(t *testing.T) {
	service := NewUsersService(newStore())
	for _, actor := range []string{"user", "anonymous", "disabled"} {
		_, err := service.ListUsers(context.Background(), actor)
		assert.ErrorIs(t, err, ErrForbidden)
	}
	users, err := service.ListUsers(context.Background(), "admin")
	assert.NoError(t, err)
	assert.Len(t, users, 6)
	assert.Equal(t, "admin2@x.no", users[0].Email)
}

func TestClaimsKeepUnrelatedValues(t *testing.T) {
	claims := map[string]interface{}{"other": true, "role": "admin"}
	assert.Equal(t, map[string]interface{}{"other": true, "role": "owner"}, claimsWithRole(claims, RoleOwner))
	assert.Equal(t, map[string]interface{}{"other": true}, claimsWithRole(claims, RoleUser))
	assert.Equal(t, RoleUser, roleFromClaims(map[string]interface{}{"role": "bogus"}))
	assert.Equal(t, RoleUser, roleFromClaims(nil))
}

func TestHTTPStatuses(t *testing.T) {
	gin.SetMode(gin.TestMode)
	tests := []struct {
		actor, method, path, body string
		want                      int
	}{
		{"owner", "GET", "/users", "", http.StatusOK},
		{"user", "GET", "/users", "", http.StatusForbidden},
		{"admin", "PUT", "/users/user/role", `{"role":"admin"}`, http.StatusOK},
		{"admin", "PUT", "/users/user/role", `{"role":"owner"}`, http.StatusForbidden},
		{"owner", "PUT", "/users/user/role", `{"role":"x"}`, http.StatusBadRequest},
		{"owner", "PUT", "/users/user/role", `nope`, http.StatusBadRequest},
		{"owner", "PUT", "/users/missing/role", `{"role":"admin"}`, http.StatusNotFound},
	}
	for _, tt := range tests {
		r := gin.New()
		r.Use(func(c *gin.Context) { c.Set("token", &auth.Token{UID: tt.actor}) })
		NewHTTPHandler(HTTPOptions{Service: NewUsersService(newStore()), Router: r})
		w := httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequest(tt.method, tt.path, strings.NewReader(tt.body)))
		assert.Equal(t, tt.want, w.Code, "%s %s %s %s", tt.actor, tt.method, tt.path, tt.body)
	}
}
