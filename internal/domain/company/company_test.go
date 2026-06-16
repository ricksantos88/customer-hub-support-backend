package company

import (
	"testing"
	"time"
)

func validAddress() Address {
	return Address{
		ZipCode: "01310930", Street: "Av. Paulista", Number: "1000",
		District: "Bela Vista", City: "São Paulo", State: "SP", Country: "BR",
	}
}

func TestEnumsValid(t *testing.T) {
	if !TaxLucroReal.Valid() || TaxRegime("x").Valid() {
		t.Error("tax regime validity wrong")
	}
	if !StatusAtiva.Valid() || RegistrationStatus("x").Valid() {
		t.Error("status validity wrong")
	}
	if !SizeEPP.Valid() || !CompanySize("").Valid() || CompanySize("x").Valid() {
		t.Error("size validity wrong (empty must be allowed)")
	}
}

func TestValidateAddress(t *testing.T) {
	if err := ValidateAddress(validAddress()); err != nil {
		t.Fatalf("valid address rejected: %v", err)
	}
	bad := validAddress()
	bad.ZipCode = "1234"
	if err := ValidateAddress(bad); err == nil {
		t.Error("short CEP should fail")
	}
	badUF := validAddress()
	badUF.State = "XX"
	if err := ValidateAddress(badUF); err != ErrInvalidUF {
		t.Errorf("invalid UF err = %v", err)
	}
	missing := validAddress()
	missing.Street = "  "
	if err := ValidateAddress(missing); err != ErrInvalidAddress {
		t.Errorf("missing street err = %v", err)
	}
}

func TestValidateCNAE(t *testing.T) {
	if err := ValidateCNAE("2599301"); err != nil {
		t.Errorf("valid CNAE rejected: %v", err)
	}
	for _, bad := range []string{"123", "12345678", "abcdefg", ""} {
		if err := ValidateCNAE(bad); err == nil {
			t.Errorf("CNAE %q should be invalid", bad)
		}
	}
}

func TestValidateCadastral(t *testing.T) {
	now := time.Date(2026, 6, 15, 0, 0, 0, 0, time.UTC)
	cap := 150000.0
	ok := ValidateCadastral("Acme LTDA", TaxLucroPresumido, StatusAtiva, SizeEPP,
		"2599301", []string{"4669999"}, &cap, nil, validAddress(), now)
	if ok != nil {
		t.Fatalf("valid cadastral rejected: %v", ok)
	}

	future := now.AddDate(1, 0, 0)
	if err := ValidateCadastral("Acme LTDA", TaxMEI, StatusAtiva, SizeMEI,
		"2599301", nil, nil, &future, validAddress(), now); err != ErrFutureFoundation {
		t.Errorf("future foundation err = %v", err)
	}

	neg := -1.0
	if err := ValidateCadastral("Acme LTDA", TaxMEI, StatusAtiva, SizeMEI,
		"2599301", nil, &neg, nil, validAddress(), now); err != ErrInvalidShareCap {
		t.Errorf("negative share capital err = %v", err)
	}

	if err := ValidateCadastral("AB", TaxMEI, StatusAtiva, SizeMEI,
		"2599301", nil, nil, nil, validAddress(), now); err != ErrLegalNameTooShort {
		t.Errorf("short legal name err = %v", err)
	}

	if err := ValidateCadastral("Acme LTDA", "bogus", StatusAtiva, SizeMEI,
		"2599301", nil, nil, nil, validAddress(), now); err != ErrInvalidTaxRegime {
		t.Errorf("bad regime err = %v", err)
	}
}
