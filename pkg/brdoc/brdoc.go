// Package brdoc validates Brazilian fiscal documents (CPF, CNPJ) including their
// check digits. These are critical validators and require 100% test coverage
// (AGENTS.md §4).
package brdoc

import (
	"errors"
	"strings"
)

// ErrInvalidCPF / ErrInvalidCNPJ are returned for malformed or check-digit-invalid
// documents. Callers map them to a 422 validation error.
var (
	ErrInvalidCPF  = errors.New("CPF inválido")
	ErrInvalidCNPJ = errors.New("CNPJ inválido")
)

// NormalizeDigits strips every non-digit rune, leaving only 0-9.
func NormalizeDigits(s string) string {
	var b strings.Builder
	for _, r := range s {
		if r >= '0' && r <= '9' {
			b.WriteRune(r)
		}
	}
	return b.String()
}

// allSame reports whether every digit in s is identical (trivial sequences such
// as 00000000000, which pass the check-digit math but are not real documents).
func allSame(s string) bool {
	for i := 1; i < len(s); i++ {
		if s[i] != s[0] {
			return false
		}
	}
	return len(s) > 0
}

// checkDigit computes a single CPF/CNPJ check digit from the given weights.
func checkDigit(digits string, weights []int) int {
	sum := 0
	for i, w := range weights {
		sum += int(digits[i]-'0') * w
	}
	rem := sum % 11
	if rem < 2 {
		return 0
	}
	return 11 - rem
}

// ValidateCPF returns nil if s is a valid CPF (11 digits, valid check digits,
// not a trivial repeated sequence). Formatting characters are ignored.
func ValidateCPF(s string) error {
	d := NormalizeDigits(s)
	if len(d) != 11 || allSame(d) {
		return ErrInvalidCPF
	}
	d1 := checkDigit(d, []int{10, 9, 8, 7, 6, 5, 4, 3, 2})
	d2 := checkDigit(d, []int{11, 10, 9, 8, 7, 6, 5, 4, 3, 2})
	if int(d[9]-'0') != d1 || int(d[10]-'0') != d2 {
		return ErrInvalidCPF
	}
	return nil
}

// ValidateCNPJ returns nil if s is a valid CNPJ (14 digits, valid check digits,
// not a trivial repeated sequence). Formatting characters are ignored.
func ValidateCNPJ(s string) error {
	d := NormalizeDigits(s)
	if len(d) != 14 || allSame(d) {
		return ErrInvalidCNPJ
	}
	d1 := checkDigit(d, []int{5, 4, 3, 2, 9, 8, 7, 6, 5, 4, 3, 2})
	d2 := checkDigit(d, []int{6, 5, 4, 3, 2, 9, 8, 7, 6, 5, 4, 3, 2})
	if int(d[12]-'0') != d1 || int(d[13]-'0') != d2 {
		return ErrInvalidCNPJ
	}
	return nil
}
