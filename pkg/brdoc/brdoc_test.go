package brdoc

import "testing"

func TestNormalizeDigits(t *testing.T) {
	cases := map[string]string{
		"390.533.447-05":     "39053344705",
		"  39053344705 ":     "39053344705",
		"12.345.678/0001-95": "12345678000195",
		"abc123":             "123",
	}
	for in, want := range cases {
		if got := NormalizeDigits(in); got != want {
			t.Errorf("NormalizeDigits(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestValidateCPF(t *testing.T) {
	tests := []struct {
		name  string
		input string
		valid bool
	}{
		{"valid formatted", "390.533.447-05", true},
		{"valid raw", "39053344705", true},
		{"valid second", "111.444.777-35", true},
		{"wrong check digit", "39053344700", false},
		{"too short", "1234567890", false},
		{"too long", "390533447050", false},
		{"all zeros (trivial)", "00000000000", false},
		{"all ones (trivial)", "11111111111", false},
		{"letters", "abcdefghijk", false},
		{"empty", "", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateCPF(tt.input)
			if (err == nil) != tt.valid {
				t.Errorf("ValidateCPF(%q) err=%v, want valid=%v", tt.input, err, tt.valid)
			}
		})
	}
}

func TestValidateCNPJ(t *testing.T) {
	tests := []struct {
		name  string
		input string
		valid bool
	}{
		{"valid formatted", "12.345.678/0001-95", true},
		{"valid raw", "12345678000195", true},
		{"wrong check digit", "12345678000190", false},
		{"too short", "1234567800019", false},
		{"all same (trivial)", "11111111111111", false},
		{"letters", "abcdefghijklmn", false},
		{"empty", "", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateCNPJ(tt.input)
			if (err == nil) != tt.valid {
				t.Errorf("ValidateCNPJ(%q) err=%v, want valid=%v", tt.input, err, tt.valid)
			}
		})
	}
}
