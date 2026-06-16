// Package companyhttp adapts the company/branch use cases to HTTP (spec 03).
package companyhttp

import (
	"time"

	domcompany "github.com/gwtech/customer-hub-support-backend/internal/domain/company"
)

// CompanyRequest is the create/update payload for a company.
type CompanyRequest struct {
	LegalName             string             `json:"legal_name"`
	TradeName             string             `json:"trade_name"`
	CNPJ                  string             `json:"cnpj"`
	StateRegistration     string             `json:"state_registration"`
	MunicipalRegistration string             `json:"municipal_registration"`
	NIRE                  string             `json:"nire"`
	FoundationDate        *string            `json:"foundation_date"`
	TaxRegime             string             `json:"tax_regime"`
	LegalNature           string             `json:"legal_nature"`
	CompanySize           string             `json:"company_size"`
	PrimaryCNAE           string             `json:"primary_cnae"`
	SecondaryCNAEs        []string           `json:"secondary_cnaes"`
	ShareCapital          *float64           `json:"share_capital"`
	RegistrationStatus    string             `json:"registration_status"`
	Phone                 string             `json:"phone"`
	Email                 string             `json:"email"`
	Address               domcompany.Address `json:"address"`
}

// BranchRequest is the create/update payload for a branch (company + matriz id).
type BranchRequest struct {
	CompanyRequest
	CompanyID string `json:"company_id"`
}

// CompanyResponse is the public representation of a company.
type CompanyResponse struct {
	ID                    string             `json:"id"`
	LegalName             string             `json:"legal_name"`
	TradeName             string             `json:"trade_name,omitempty"`
	CNPJ                  string             `json:"cnpj"`
	StateRegistration     string             `json:"state_registration,omitempty"`
	MunicipalRegistration string             `json:"municipal_registration,omitempty"`
	NIRE                  string             `json:"nire,omitempty"`
	FoundationDate        *time.Time         `json:"foundation_date,omitempty"`
	TaxRegime             string             `json:"tax_regime"`
	LegalNature           string             `json:"legal_nature,omitempty"`
	CompanySize           string             `json:"company_size,omitempty"`
	PrimaryCNAE           string             `json:"primary_cnae"`
	SecondaryCNAEs        []string           `json:"secondary_cnaes,omitempty"`
	ShareCapital          *float64           `json:"share_capital,omitempty"`
	RegistrationStatus    string             `json:"registration_status"`
	Phone                 string             `json:"phone,omitempty"`
	Email                 string             `json:"email,omitempty"`
	Address               domcompany.Address `json:"address"`
	Active                bool               `json:"active"`
	CreatedBy             string             `json:"created_by"`
	CreatedAt             time.Time          `json:"created_at"`
	UpdatedAt             *time.Time         `json:"updated_at"`
}

// BranchResponse is the public representation of a branch.
type BranchResponse struct {
	CompanyResponse
	CompanyID string `json:"company_id"`
}

// LinkUsersRequest is the body to link users to a company.
type LinkUsersRequest struct {
	UserIDs []string `json:"user_ids"`
}

// LinkResponse represents a single user/company link.
type LinkResponse struct {
	ID        string    `json:"id"`
	UserID    string    `json:"user_id"`
	CompanyID *string   `json:"company_id"`
	BranchID  *string   `json:"branch_id"`
	CreatedAt time.Time `json:"created_at"`
}

// Pagination is the shared pagination block.
type Pagination struct {
	Limit  int `json:"limit"`
	Offset int `json:"offset"`
	Total  int `json:"total"`
}

// PaginatedCompanies is the company listing envelope.
type PaginatedCompanies struct {
	Data       []CompanyResponse `json:"data"`
	Pagination Pagination        `json:"pagination"`
}

// PaginatedBranches is the branch listing envelope.
type PaginatedBranches struct {
	Data       []BranchResponse `json:"data"`
	Pagination Pagination       `json:"pagination"`
}

func toCompanyResponse(c *domcompany.Company) CompanyResponse {
	return CompanyResponse{
		ID: c.ID, LegalName: c.LegalName, TradeName: c.TradeName, CNPJ: c.CNPJ,
		StateRegistration: c.StateRegistration, MunicipalRegistration: c.MunicipalRegistration,
		NIRE: c.NIRE, FoundationDate: c.FoundationDate, TaxRegime: string(c.TaxRegime),
		LegalNature: c.LegalNature, CompanySize: string(c.CompanySize), PrimaryCNAE: c.PrimaryCNAE,
		SecondaryCNAEs: c.SecondaryCNAEs, ShareCapital: c.ShareCapital,
		RegistrationStatus: string(c.RegistrationStatus), Phone: c.Phone, Email: c.Email,
		Address: c.Address, Active: c.Active, CreatedBy: c.CreatedBy, CreatedAt: c.CreatedAt,
		UpdatedAt: c.UpdatedAt,
	}
}

func toBranchResponse(b *domcompany.Branch) BranchResponse {
	return BranchResponse{
		CompanyResponse: CompanyResponse{
			ID: b.ID, LegalName: b.LegalName, TradeName: b.TradeName, CNPJ: b.CNPJ,
			StateRegistration: b.StateRegistration, MunicipalRegistration: b.MunicipalRegistration,
			NIRE: b.NIRE, FoundationDate: b.FoundationDate, TaxRegime: string(b.TaxRegime),
			LegalNature: b.LegalNature, CompanySize: string(b.CompanySize), PrimaryCNAE: b.PrimaryCNAE,
			SecondaryCNAEs: b.SecondaryCNAEs, ShareCapital: b.ShareCapital,
			RegistrationStatus: string(b.RegistrationStatus), Phone: b.Phone, Email: b.Email,
			Address: b.Address, Active: b.Active, CreatedBy: b.CreatedBy, CreatedAt: b.CreatedAt,
			UpdatedAt: b.UpdatedAt,
		},
		CompanyID: b.CompanyID,
	}
}

func toLinkResponse(l domcompany.UserCompanyLink) LinkResponse {
	return LinkResponse{ID: l.ID, UserID: l.UserID, CompanyID: l.CompanyID, BranchID: l.BranchID, CreatedAt: l.CreatedAt}
}
