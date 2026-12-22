package users

import "errors"

// Role is stored in the "role" custom claim of a Firebase user. Only the Admin
// SDK can write custom claims, so clients cannot change their own role.
type Role string

const (
	RoleUser  Role = "user"
	RoleAdmin Role = "admin"
	RoleOwner Role = "owner"

	roleClaim = "role"
)

var (
	ErrForbidden    = errors.New("you are not allowed to do this")
	ErrOwnRole      = errors.New("you cannot change your own role")
	ErrInvalidRole  = errors.New("role must be user, admin or owner")
	ErrUserNotFound = errors.New("user not found")
)

func (r Role) Valid() bool {
	return r == RoleUser || r == RoleAdmin || r == RoleOwner
}

func (r Role) canManageUsers() bool {
	return r == RoleAdmin || r == RoleOwner
}

// canChangeRole reports whether actor may move a user from current to next.
// Owners can set any role. Admins can only add and remove admins.
func canChangeRole(actor, current, next Role) bool {
	switch actor {
	case RoleOwner:
		return true
	case RoleAdmin:
		return current != RoleOwner && next != RoleOwner
	default:
		return false
	}
}

func roleFromClaims(claims map[string]interface{}) Role {
	value, _ := claims[roleClaim].(string)
	if role := Role(value); role.Valid() {
		return role
	}
	return RoleUser
}

// claimsWithRole returns a copy of claims with the role set, keeping any others.
func claimsWithRole(claims map[string]interface{}, role Role) map[string]interface{} {
	updated := make(map[string]interface{}, len(claims)+1)
	for key, value := range claims {
		updated[key] = value
	}
	if role == RoleUser {
		delete(updated, roleClaim)
	} else {
		updated[roleClaim] = string(role)
	}
	return updated
}
