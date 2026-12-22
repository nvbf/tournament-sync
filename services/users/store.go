package users

import (
	"context"

	firebase "firebase.google.com/go/v4"
	auth "firebase.google.com/go/v4/auth"
	"google.golang.org/api/iterator"
)

// User is a registered account. Anonymous users are never exposed.
type User struct {
	UID   string `json:"uid"`
	Email string `json:"email"`
	Role  Role   `json:"role"`

	disabled bool
}

// Store reads and writes accounts in Firebase Auth.
type Store struct {
	firebaseApp *firebase.App
}

func NewStore(firebaseApp *firebase.App) *Store {
	return &Store{firebaseApp: firebaseApp}
}

func (s *Store) Get(ctx context.Context, uid string) (User, error) {
	client, err := s.firebaseApp.Auth(ctx)
	if err != nil {
		return User{}, err
	}
	record, err := client.GetUser(ctx, uid)
	return toUser(record, err)
}

func (s *Store) GetByEmail(ctx context.Context, email string) (User, error) {
	client, err := s.firebaseApp.Auth(ctx)
	if err != nil {
		return User{}, err
	}
	record, err := client.GetUserByEmail(ctx, email)
	return toUser(record, err)
}

func (s *Store) List(ctx context.Context) ([]User, error) {
	client, err := s.firebaseApp.Auth(ctx)
	if err != nil {
		return nil, err
	}

	users := []User{}
	iter := client.Users(ctx, "")
	for {
		record, err := iter.Next()
		if err == iterator.Done {
			return users, nil
		}
		if err != nil {
			return nil, err
		}
		if record.Email == "" {
			continue
		}
		user, _ := toUser(record.UserRecord, nil)
		users = append(users, user)
	}
}

func (s *Store) SetRole(ctx context.Context, uid string, role Role) error {
	client, err := s.firebaseApp.Auth(ctx)
	if err != nil {
		return err
	}
	record, err := client.GetUser(ctx, uid)
	if err != nil {
		return err
	}
	// Setting claims replaces all of them, so keep the ones we don't own.
	return client.SetCustomUserClaims(ctx, uid, claimsWithRole(record.CustomClaims, role))
}

func toUser(record *auth.UserRecord, err error) (User, error) {
	if auth.IsUserNotFound(err) {
		return User{}, ErrUserNotFound
	}
	if err != nil {
		return User{}, err
	}
	return User{
		UID:      record.UID,
		Email:    record.Email,
		Role:     roleFromClaims(record.CustomClaims),
		disabled: record.Disabled,
	}, nil
}
