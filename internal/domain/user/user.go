// Package user holds the identity domain: the User entity, roles and the
// creation hierarchy / visibility rules (spec 02). It has zero external
// dependencies (AGENTS.md §1).
package user

import "time"

// Role enumerates the system roles in descending authority.
type Role string

const (
	RoleMaster  Role = "master"
	RoleAdmin   Role = "admin"
	RoleManager Role = "manager"
	RoleClient  Role = "client"
)

// Valid reports whether r is a known role.
func (r Role) Valid() bool {
	switch r {
	case RoleMaster, RoleAdmin, RoleManager, RoleClient:
		return true
	default:
		return false
	}
}

// creatableBy maps each role to the set of roles it is allowed to create (RN01).
var creatableBy = map[Role]map[Role]bool{
	RoleMaster:  {RoleMaster: true, RoleAdmin: true, RoleManager: true, RoleClient: true},
	RoleAdmin:   {RoleManager: true, RoleClient: true},
	RoleManager: {RoleClient: true},
	RoleClient:  {},
}

// CanCreate reports whether a user with role `creator` may create role `target`
// (RN01). A client can create nobody.
func (r Role) CanCreate(target Role) bool {
	return creatableBy[r][target]
}

// User is the identity aggregate. PasswordHash is never serialized (AGENTS.md §6).
type User struct {
	ID           string
	Name         string
	Email        string
	PasswordHash string
	Document     string // CPF, 11 digits, digits only
	Role         Role
	ManagerID    *string // creator (manager+); nil for public registration
	Active       bool
	CreatedAt    time.Time
	UpdatedAt    *time.Time
}

// CanList reports whether this user may list other users at all (RN04). A client
// cannot list users.
func (u *User) CanListUsers() bool {
	return u.Role == RoleMaster || u.Role == RoleAdmin || u.Role == RoleManager
}

// SeesAllUsers reports whether this user sees every user (master/admin) versus
// only those they manage (RN04).
func (u *User) SeesAllUsers() bool {
	return u.Role == RoleMaster || u.Role == RoleAdmin
}

// CanAccessUser reports whether this user may read/update the target user (RN07).
// master/admin access anyone; manager/client only their own record.
func (u *User) CanAccessUser(targetID string) bool {
	if u.SeesAllUsers() {
		return true
	}
	return u.ID == targetID
}
