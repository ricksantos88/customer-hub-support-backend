package user

import "testing"

func TestRoleCanCreate(t *testing.T) {
	tests := []struct {
		creator Role
		target  Role
		allowed bool
	}{
		{RoleMaster, RoleMaster, true},
		{RoleMaster, RoleAdmin, true},
		{RoleMaster, RoleClient, true},
		{RoleAdmin, RoleMaster, false},
		{RoleAdmin, RoleManager, true},
		{RoleAdmin, RoleClient, true},
		{RoleManager, RoleClient, true},
		{RoleManager, RoleManager, false},
		{RoleManager, RoleAdmin, false},
		{RoleClient, RoleClient, false},
		{RoleClient, RoleManager, false},
	}
	for _, tt := range tests {
		if got := tt.creator.CanCreate(tt.target); got != tt.allowed {
			t.Errorf("%s.CanCreate(%s) = %v, want %v", tt.creator, tt.target, got, tt.allowed)
		}
	}
}

func TestRoleValid(t *testing.T) {
	for _, r := range []Role{RoleMaster, RoleAdmin, RoleManager, RoleClient} {
		if !r.Valid() {
			t.Errorf("%s should be valid", r)
		}
	}
	if Role("root").Valid() {
		t.Error("unknown role should be invalid")
	}
}

func TestVisibilityRules(t *testing.T) {
	master := &User{ID: "m", Role: RoleMaster}
	manager := &User{ID: "g", Role: RoleManager}
	client := &User{ID: "c", Role: RoleClient}

	if !master.SeesAllUsers() || !master.CanListUsers() {
		t.Error("master should see and list all users")
	}
	if manager.SeesAllUsers() {
		t.Error("manager should not see all users")
	}
	if !manager.CanListUsers() {
		t.Error("manager should be able to list (own) users")
	}
	if client.CanListUsers() {
		t.Error("client should not list users (RN04)")
	}
	if !manager.CanAccessUser("g") || manager.CanAccessUser("other") {
		t.Error("manager should access only own record (RN07)")
	}
	if !master.CanAccessUser("anyone") {
		t.Error("master should access any record (RN07)")
	}
}

func TestValidatePassword(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		wantErr error
	}{
		{"valid", "Str0ng@Pass", nil},
		{"too short", "Ab1@", ErrPasswordTooShort},
		{"no upper", "str0ng@pass", ErrPasswordNoUpper},
		{"no digit", "Strong@Pass", ErrPasswordNoDigit},
		{"no symbol", "Strong1Pass", ErrPasswordNoSymbol},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := ValidatePassword(tt.input); err != tt.wantErr {
				t.Errorf("ValidatePassword(%q) = %v, want %v", tt.input, err, tt.wantErr)
			}
		})
	}
}

func TestNormalizeEmail(t *testing.T) {
	if got := NormalizeEmail("  Ana@Ex.COM "); got != "ana@ex.com" {
		t.Errorf("NormalizeEmail = %q", got)
	}
}

func TestValidateName(t *testing.T) {
	if _, err := ValidateName("  Jo "); err != ErrNameTooShort {
		t.Errorf("short name err = %v", err)
	}
	got, err := ValidateName("  Ana Souza  ")
	if err != nil || got != "Ana Souza" {
		t.Errorf("ValidateName trim/ok failed: %q %v", got, err)
	}
	long := make([]byte, 256)
	for i := range long {
		long[i] = 'a'
	}
	if _, err := ValidateName(string(long)); err != ErrNameTooLong {
		t.Errorf("long name err = %v", err)
	}
}
