package user

import (
	"errors"
	"strings"
	"unicode"
)

// Validation errors surfaced by the identity domain. Handlers map these to 422.
var (
	ErrPasswordTooShort = errors.New("a senha deve ter ao menos 8 caracteres")
	ErrPasswordNoUpper  = errors.New("a senha deve conter ao menos uma letra maiúscula")
	ErrPasswordNoDigit  = errors.New("a senha deve conter ao menos um dígito")
	ErrPasswordNoSymbol = errors.New("a senha deve conter ao menos um caractere especial")
	ErrNameTooShort     = errors.New("o nome deve ter ao menos 3 caracteres")
	ErrNameTooLong      = errors.New("o nome deve ter no máximo 255 caracteres")
)

const minPasswordLen = 8

// ValidatePassword enforces V-Password (spec 02 §Validações): min length 8, at
// least one uppercase letter, one digit and one special character. This is a
// critical validator (100% coverage, AGENTS.md §4).
func ValidatePassword(p string) error {
	if len(p) < minPasswordLen {
		return ErrPasswordTooShort
	}
	var hasUpper, hasDigit, hasSymbol bool
	for _, r := range p {
		switch {
		case unicode.IsUpper(r):
			hasUpper = true
		case unicode.IsDigit(r):
			hasDigit = true
		case unicode.IsPunct(r) || unicode.IsSymbol(r):
			hasSymbol = true
		}
	}
	switch {
	case !hasUpper:
		return ErrPasswordNoUpper
	case !hasDigit:
		return ErrPasswordNoDigit
	case !hasSymbol:
		return ErrPasswordNoSymbol
	}
	return nil
}

// NormalizeEmail trims and lowercases an email for storage/comparison.
func NormalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}

// ValidateName trims and checks the name length (3..255).
func ValidateName(name string) (string, error) {
	name = strings.TrimSpace(name)
	switch {
	case len(name) < 3:
		return "", ErrNameTooShort
	case len(name) > 255:
		return "", ErrNameTooLong
	}
	return name, nil
}
