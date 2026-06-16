// Package company holds the company/branch domain (spec 03): the Company matriz,
// the Branch filial, the embedded Address value object, the BR market enums and
// the link relationships. Zero external dependencies (AGENTS.md §1).
package company

import "time"

// TaxRegime is the Brazilian tax regime enum.
type TaxRegime string

const (
	TaxSimplesNacional TaxRegime = "simples_nacional"
	TaxLucroPresumido  TaxRegime = "lucro_presumido"
	TaxLucroReal       TaxRegime = "lucro_real"
	TaxMEI             TaxRegime = "mei"
)

func (t TaxRegime) Valid() bool {
	switch t {
	case TaxSimplesNacional, TaxLucroPresumido, TaxLucroReal, TaxMEI:
		return true
	}
	return false
}

// RegistrationStatus is the cadastral situation enum.
type RegistrationStatus string

const (
	StatusAtiva    RegistrationStatus = "ativa"
	StatusSuspensa RegistrationStatus = "suspensa"
	StatusInapta   RegistrationStatus = "inapta"
	StatusBaixada  RegistrationStatus = "baixada"
	StatusNula     RegistrationStatus = "nula"
)

func (s RegistrationStatus) Valid() bool {
	switch s {
	case StatusAtiva, StatusSuspensa, StatusInapta, StatusBaixada, StatusNula:
		return true
	}
	return false
}

// CompanySize is the company size enum (LC 123/2006).
type CompanySize string

const (
	SizeMEI    CompanySize = "mei"
	SizeME     CompanySize = "me"
	SizeEPP    CompanySize = "epp"
	SizeDemais CompanySize = "demais"
)

func (c CompanySize) Valid() bool {
	switch c {
	case SizeMEI, SizeME, SizeEPP, SizeDemais, "":
		return true // empty allowed: company_size is optional
	}
	return false
}

// Address is the embedded address value object. All fields required except
// Complement (spec 03 §2.5).
type Address struct {
	ZipCode    string `json:"zip_code"`
	Street     string `json:"street"`
	Number     string `json:"number"`
	Complement string `json:"complement,omitempty"`
	District   string `json:"district"`
	City       string `json:"city"`
	State      string `json:"state"`
	Country    string `json:"country"`
}

// Company is the matriz aggregate.
type Company struct {
	ID                    string
	LegalName             string
	TradeName             string
	CNPJ                  string
	StateRegistration     string
	MunicipalRegistration string
	NIRE                  string
	FoundationDate        *time.Time
	TaxRegime             TaxRegime
	LegalNature           string
	CompanySize           CompanySize
	PrimaryCNAE           string
	SecondaryCNAEs        []string
	ShareCapital          *float64
	RegistrationStatus    RegistrationStatus
	Phone                 string
	Email                 string
	Address               Address
	Active                bool
	CreatedBy             string
	CreatedAt             time.Time
	UpdatedAt             *time.Time
}

// Branch is the filial aggregate; it carries the same cadastral fields as a
// Company plus the mandatory, immutable link to its matriz (CompanyID).
type Branch struct {
	ID                    string
	CompanyID             string
	LegalName             string
	TradeName             string
	CNPJ                  string
	StateRegistration     string
	MunicipalRegistration string
	NIRE                  string
	FoundationDate        *time.Time
	TaxRegime             TaxRegime
	LegalNature           string
	CompanySize           CompanySize
	PrimaryCNAE           string
	SecondaryCNAEs        []string
	ShareCapital          *float64
	RegistrationStatus    RegistrationStatus
	Phone                 string
	Email                 string
	Address               Address
	Active                bool
	CreatedBy             string
	CreatedAt             time.Time
	UpdatedAt             *time.Time
}
