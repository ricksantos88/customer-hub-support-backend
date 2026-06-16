package company

import (
	"errors"
	"regexp"
	"strings"
	"time"
)

// Domain validation errors. The application layer maps them to 422.
var (
	ErrLegalNameTooShort = errors.New("razão social deve ter ao menos 3 caracteres")
	ErrInvalidTaxRegime  = errors.New("regime tributário inválido")
	ErrInvalidStatus     = errors.New("situação cadastral inválida")
	ErrInvalidSize       = errors.New("porte da empresa inválido")
	ErrInvalidCNAE       = errors.New("CNAE deve ter 7 dígitos")
	ErrInvalidShareCap   = errors.New("capital social deve ser >= 0")
	ErrFutureFoundation  = errors.New("data de fundação não pode ser futura")
	ErrInvalidAddress    = errors.New("endereço incompleto ou inválido")
	ErrInvalidUF         = errors.New("UF inválida")
)

var (
	cnaeRe = regexp.MustCompile(`^\d{7}$`)
	cepRe  = regexp.MustCompile(`^\d{8}$`)
)

// validUFs is the set of Brazilian federation units.
var validUFs = map[string]bool{
	"AC": true, "AL": true, "AP": true, "AM": true, "BA": true, "CE": true,
	"DF": true, "ES": true, "GO": true, "MA": true, "MT": true, "MS": true,
	"MG": true, "PA": true, "PB": true, "PR": true, "PE": true, "PI": true,
	"RJ": true, "RN": true, "RS": true, "RO": true, "RR": true, "SC": true,
	"SP": true, "SE": true, "TO": true,
}

// ValidateCNAE checks a 7-digit CNAE code.
func ValidateCNAE(code string) error {
	if !cnaeRe.MatchString(code) {
		return ErrInvalidCNAE
	}
	return nil
}

// ValidateAddress validates the embedded address (spec 03 §2.5).
func ValidateAddress(a Address) error {
	if !cepRe.MatchString(a.ZipCode) {
		return ErrInvalidAddress
	}
	if strings.TrimSpace(a.Street) == "" || strings.TrimSpace(a.Number) == "" ||
		strings.TrimSpace(a.District) == "" || strings.TrimSpace(a.City) == "" {
		return ErrInvalidAddress
	}
	if !validUFs[strings.ToUpper(a.State)] {
		return ErrInvalidUF
	}
	return nil
}

// FieldErrors validates the shared cadastral fields and returns the first error.
// cnpjValidator is injected so the domain stays free of the brdoc dependency
// detail while remaining the single source of validation rules.
func ValidateCadastral(legalName string, regime TaxRegime, status RegistrationStatus,
	size CompanySize, primaryCNAE string, secondaryCNAEs []string,
	shareCapital *float64, foundation *time.Time, addr Address, now time.Time) error {

	if len(strings.TrimSpace(legalName)) < 3 {
		return ErrLegalNameTooShort
	}
	if !regime.Valid() {
		return ErrInvalidTaxRegime
	}
	if status != "" && !status.Valid() {
		return ErrInvalidStatus
	}
	if !size.Valid() {
		return ErrInvalidSize
	}
	if err := ValidateCNAE(primaryCNAE); err != nil {
		return err
	}
	for _, c := range secondaryCNAEs {
		if err := ValidateCNAE(c); err != nil {
			return err
		}
	}
	if shareCapital != nil && *shareCapital < 0 {
		return ErrInvalidShareCap
	}
	if foundation != nil && foundation.After(now) {
		return ErrFutureFoundation
	}
	return ValidateAddress(addr)
}
