package company

import (
	"context"
	"errors"
	"time"
)

// Sentinel errors mapped by the application layer to API errors.
var (
	ErrNotFound     = errors.New("empresa não encontrada")
	ErrCNPJTaken    = errors.New("CNPJ já cadastrado entre registros ativos")
	ErrLinkExists   = errors.New("vínculo já existe")
	ErrMatrizClosed = errors.New("matriz inexistente ou inativa")
)

// UserCompanyLink links a master/admin/manager user to a company or branch.
type UserCompanyLink struct {
	ID        string
	UserID    string
	CompanyID *string
	BranchID  *string
	CreatedAt time.Time
}

// ClientCompanyLink links a client user to a company or branch.
type ClientCompanyLink struct {
	ID        string
	ClientID  string
	CompanyID *string
	BranchID  *string
	CreatedAt time.Time
}

// ListFilter carries pagination, filters and an allow-listed sort for companies.
type ListFilter struct {
	Limit              int
	Offset             int
	Active             *bool
	City               string
	TaxRegime          string
	RegistrationStatus string
	CompanyID          string // branches: filter by matriz
	Sort               string // validated against an allow-list
	// ScopedUserID, when set, restricts results to companies/branches the user is
	// linked to (manager scope, RN02).
	ScopedUserID string
}

// CompanyPage is a paginated company result.
type CompanyPage struct {
	Data   []Company
	Total  int
	Limit  int
	Offset int
}

// BranchPage is a paginated branch result.
type BranchPage struct {
	Data   []Branch
	Total  int
	Limit  int
	Offset int
}

// Repository persists companies, branches and their links. Implementations run
// create+link and cascade soft-delete in transactions (spec 03 §5.2).
type Repository interface {
	// Companies
	CreateCompany(ctx context.Context, c *Company, creatorID string) error
	GetCompany(ctx context.Context, id string) (*Company, error)
	ListCompanies(ctx context.Context, f ListFilter) (*CompanyPage, error)
	UpdateCompany(ctx context.Context, c *Company) error
	SoftDeleteCompanyCascade(ctx context.Context, id string, now time.Time) error
	UserLinkedToCompany(ctx context.Context, userID, companyID string) (bool, error)

	// Branches
	CreateBranch(ctx context.Context, b *Branch, creatorID string) error
	GetBranch(ctx context.Context, id string) (*Branch, error)
	ListBranches(ctx context.Context, f ListFilter) (*BranchPage, error)
	UpdateBranch(ctx context.Context, b *Branch) error
	SoftDeleteBranch(ctx context.Context, id string, now time.Time) error

	// Links (users)
	ListCompanyUsers(ctx context.Context, companyID string) ([]UserCompanyLink, error)
	LinkUser(ctx context.Context, companyID, userID string) (*UserCompanyLink, error)
	UnlinkUser(ctx context.Context, companyID, userID string) error

	// Client companies
	ListClientCompanies(ctx context.Context, clientID string) (*CompanyPage, error)
}
