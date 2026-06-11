package user

import (
	"time"

	"github.com/google/uuid"
)

type Role string

const (
	RoleMaster     Role = "master"
	RoleAdmin      Role = "admin"
	RoleManager    Role = "manager"
	RoleSingleUser Role = "single_user"
)

func (r Role) CanCreate() bool {
	return r == RoleMaster || r == RoleAdmin
}

func (r Role) IsPrivileged() bool {
	return r == RoleMaster || r == RoleAdmin
}

type User struct {
	ID           uuid.UUID  `json:"id"`
	Email        string     `json:"email"`
	Document     string     `json:"document"`
	PasswordHash string     `json:"-"`
	Role         Role       `json:"role"`
	CompanyID    uuid.UUID  `json:"company_id"`
	ParentUserID *uuid.UUID `json:"parent_user_id,omitempty"`
	Active       bool       `json:"active"`
	CreatedAt    time.Time  `json:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at"`
}
