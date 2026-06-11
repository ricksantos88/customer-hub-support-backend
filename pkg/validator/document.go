package validator

import "regexp"

var nonDigit = regexp.MustCompile(`\D`)

func OnlyDigits(s string) string {
	return nonDigit.ReplaceAllString(s, "")
}

func ValidateCPF(cpf string) bool {
	d := OnlyDigits(cpf)
	if len(d) != 11 {
		return false
	}
	if allSame(d) {
		return false
	}
	return d[9] == cpfDigit(d, 10) && d[10] == cpfDigit(d, 11)
}

func cpfDigit(d string, length int) byte {
	sum := 0
	for i := 0; i < length-1; i++ {
		sum += int(d[i]-'0') * (length - i)
	}
	rem := sum % 11
	if rem < 2 {
		return '0'
	}
	return byte('0' + 11 - rem)
}

func ValidateCNPJ(cnpj string) bool {
	d := OnlyDigits(cnpj)
	if len(d) != 14 {
		return false
	}
	if allSame(d) {
		return false
	}
	w1 := []int{5, 4, 3, 2, 9, 8, 7, 6, 5, 4, 3, 2}
	w2 := []int{6, 5, 4, 3, 2, 9, 8, 7, 6, 5, 4, 3, 2}
	return d[12] == cnpjDigit(d, w1) && d[13] == cnpjDigit(d, w2)
}

func cnpjDigit(d string, weights []int) byte {
	sum := 0
	for i, w := range weights {
		sum += int(d[i]-'0') * w
	}
	rem := sum % 11
	if rem < 2 {
		return '0'
	}
	return byte('0' + 11 - rem)
}

func allSame(s string) bool {
	for i := 1; i < len(s); i++ {
		if s[i] != s[0] {
			return false
		}
	}
	return true
}

func ValidateDocument(doc string) bool {
	d := OnlyDigits(doc)
	switch len(d) {
	case 11:
		return ValidateCPF(d)
	case 14:
		return ValidateCNPJ(d)
	default:
		return false
	}
}
