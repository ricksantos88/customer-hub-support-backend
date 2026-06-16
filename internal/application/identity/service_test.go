package identity

import (
	"context"
	"errors"
	"testing"
	"time"

	domuser "github.com/gwtech/customer-hub-support-backend/internal/domain/user"
	"github.com/gwtech/customer-hub-support-backend/pkg/apperrors"
)

// --- in-memory fakes ---

type fakeUsers struct {
	byID    map[string]*domuser.User
	byEmail map[string]*domuser.User
	seq     int
}

func newFakeUsers() *fakeUsers {
	return &fakeUsers{byID: map[string]*domuser.User{}, byEmail: map[string]*domuser.User{}}
}

func (f *fakeUsers) Create(_ context.Context, u *domuser.User) error {
	if _, ok := f.byEmail[u.Email]; ok {
		return domuser.ErrEmailTaken
	}
	f.seq++
	u.ID = string(rune('a' + f.seq))
	u.CreatedAt = time.Now()
	cp := *u
	f.byID[u.ID] = &cp
	f.byEmail[u.Email] = &cp
	return nil
}
func (f *fakeUsers) GetByID(_ context.Context, id string) (*domuser.User, error) {
	if u, ok := f.byID[id]; ok {
		cp := *u
		return &cp, nil
	}
	return nil, domuser.ErrNotFound
}
func (f *fakeUsers) GetByEmail(_ context.Context, e string) (*domuser.User, error) {
	if u, ok := f.byEmail[e]; ok {
		cp := *u
		return &cp, nil
	}
	return nil, domuser.ErrNotFound
}
func (f *fakeUsers) List(_ context.Context, fl domuser.ListFilter) (*domuser.Page, error) {
	var out []domuser.User
	for _, u := range f.byID {
		if fl.ManagerID != nil && (u.ManagerID == nil || *u.ManagerID != *fl.ManagerID) {
			continue
		}
		out = append(out, *u)
	}
	return &domuser.Page{Data: out, Total: len(out), Limit: fl.Limit, Offset: fl.Offset}, nil
}
func (f *fakeUsers) Update(_ context.Context, u *domuser.User) error {
	if _, ok := f.byID[u.ID]; !ok {
		return domuser.ErrNotFound
	}
	cp := *u
	f.byID[u.ID] = &cp
	return nil
}
func (f *fakeUsers) SoftDelete(_ context.Context, id string, now time.Time) error {
	u, ok := f.byID[id]
	if !ok {
		return domuser.ErrNotFound
	}
	u.Active = false
	u.UpdatedAt = &now
	return nil
}
func (f *fakeUsers) UpdatePassword(_ context.Context, id, hash string, now time.Time) error {
	u, ok := f.byID[id]
	if !ok {
		return domuser.ErrNotFound
	}
	u.PasswordHash = hash
	return nil
}

type fakeTokens struct {
	stored map[string]*domuser.RefreshToken
}

func newFakeTokens() *fakeTokens { return &fakeTokens{stored: map[string]*domuser.RefreshToken{}} }
func (f *fakeTokens) Store(_ context.Context, rt *domuser.RefreshToken) error {
	rt.ID = rt.TokenHash
	f.stored[rt.TokenHash] = rt
	return nil
}
func (f *fakeTokens) GetByHash(_ context.Context, h string) (*domuser.RefreshToken, error) {
	if rt, ok := f.stored[h]; ok {
		return rt, nil
	}
	return nil, domuser.ErrNotFound
}
func (f *fakeTokens) Revoke(_ context.Context, id string, now time.Time) error {
	if rt, ok := f.stored[id]; ok {
		rt.RevokedAt = &now
	}
	return nil
}
func (f *fakeTokens) RevokeAllForUser(_ context.Context, uid string, now time.Time) error {
	for _, rt := range f.stored {
		if rt.UserID == uid {
			rt.RevokedAt = &now
		}
	}
	return nil
}

// plainHasher makes assertions trivial: "hash" is "h:"+plain.
type plainHasher struct{}

func (plainHasher) Hash(p string) (string, error) { return "h:" + p, nil }
func (plainHasher) Verify(hash, p string) bool    { return hash == "h:"+p }

type fakeIssuer struct{ n int }

func (i *fakeIssuer) IssueAccessToken(uid string, _ domuser.Role, _ time.Time) (string, error) {
	return "access-" + uid, nil
}
func (i *fakeIssuer) NewRefreshToken() (string, string, error) {
	i.n++
	tok := "tok" + string(rune('0'+i.n))
	return tok, "hash-" + tok, nil
}
func (i *fakeIssuer) HashRefreshToken(t string) string { return "hash-" + t }
func (i *fakeIssuer) AccessTTLSeconds() int            { return 43200 }
func (i *fakeIssuer) RefreshTTL() time.Duration        { return 7 * 24 * time.Hour }

func newService() (*Service, *fakeUsers, *fakeTokens) {
	users := newFakeUsers()
	tokens := newFakeTokens()
	return NewService(users, tokens, plainHasher{}, &fakeIssuer{}), users, tokens
}

const validCPF = "39053344705"
const validCPF2 = "11144477735"

func TestRegister_ForcesManager(t *testing.T) {
	s, _, _ := newService()
	u, err := s.Register(context.Background(), RegisterInput{
		Name: "Ana Souza", Email: "ana@ex.com", Document: validCPF, Password: "Str0ng@Pass",
	})
	if err != nil {
		t.Fatalf("Register error: %v", err)
	}
	if u.Role != domuser.RoleManager {
		t.Errorf("role = %s, want manager", u.Role)
	}
	if u.ManagerID != nil {
		t.Errorf("manager_id should be nil on public register")
	}
	if u.PasswordHash == "Str0ng@Pass" {
		t.Error("password must be hashed, never stored plain")
	}
}

func TestRegister_WeakPasswordAndBadCPF(t *testing.T) {
	s, _, _ := newService()
	_, err := s.Register(context.Background(), RegisterInput{Name: "Ana Souza", Email: "a@b.com", Document: validCPF, Password: "weak"})
	assertStatus(t, err, 422)
	_, err = s.Register(context.Background(), RegisterInput{Name: "Ana Souza", Email: "a@b.com", Document: "00000000000", Password: "Str0ng@Pass"})
	assertStatus(t, err, 422)
}

func TestRegister_DuplicateEmailConflict(t *testing.T) {
	s, _, _ := newService()
	in := RegisterInput{Name: "Ana Souza", Email: "ana@ex.com", Document: validCPF, Password: "Str0ng@Pass"}
	if _, err := s.Register(context.Background(), in); err != nil {
		t.Fatal(err)
	}
	in.Document = validCPF2
	_, err := s.Register(context.Background(), in)
	assertStatus(t, err, 409)
}

func TestCreate_RBACHierarchy(t *testing.T) {
	s, _, _ := newService()
	master := &domuser.User{ID: "master", Role: domuser.RoleMaster}
	manager := &domuser.User{ID: "mgr", Role: domuser.RoleManager}
	client := &domuser.User{ID: "cli", Role: domuser.RoleClient}

	// master creates admin -> ok
	if _, err := s.Create(context.Background(), master, CreateInput{
		RegisterInput: RegisterInput{Name: "Adm User", Email: "adm@ex.com", Document: validCPF, Password: "Str0ng@Pass"},
		Role:          domuser.RoleAdmin,
	}); err != nil {
		t.Fatalf("master->admin should succeed: %v", err)
	}
	// manager creates admin -> 403
	_, err := s.Create(context.Background(), manager, CreateInput{
		RegisterInput: RegisterInput{Name: "Adm User", Email: "adm2@ex.com", Document: validCPF2, Password: "Str0ng@Pass"},
		Role:          domuser.RoleAdmin,
	})
	assertStatus(t, err, 403)
	// manager creates client -> ok and manager_id set
	u, err := s.Create(context.Background(), manager, CreateInput{
		RegisterInput: RegisterInput{Name: "Cli User", Email: "cli@ex.com", Document: validCPF2, Password: "Str0ng@Pass"},
		Role:          domuser.RoleClient,
	})
	if err != nil {
		t.Fatalf("manager->client should succeed: %v", err)
	}
	if u.ManagerID == nil || *u.ManagerID != "mgr" {
		t.Error("manager_id should equal creator id (RN03)")
	}
	// client creates anyone -> 403
	_, err = s.Create(context.Background(), client, CreateInput{
		RegisterInput: RegisterInput{Name: "X User", Email: "x@ex.com", Document: validCPF, Password: "Str0ng@Pass"},
		Role:          domuser.RoleClient,
	})
	assertStatus(t, err, 403)
}

func TestLogin_InactiveAndWrongAreGeneric(t *testing.T) {
	s, users, _ := newService()
	reg, _ := s.Register(context.Background(), RegisterInput{Name: "Ana Souza", Email: "ana@ex.com", Document: validCPF, Password: "Str0ng@Pass"})

	// wrong password
	_, err := s.Login(context.Background(), "ana@ex.com", "Wr0ng@Pass")
	assertStatus(t, err, 401)
	// nonexistent
	_, err = s.Login(context.Background(), "nope@ex.com", "Str0ng@Pass")
	assertStatus(t, err, 401)

	// deactivate then login -> 401 (RN09)
	users.byID[reg.ID].Active = false
	users.byEmail[reg.Email].Active = false
	_, err = s.Login(context.Background(), "ana@ex.com", "Str0ng@Pass")
	assertStatus(t, err, 401)
}

func TestRefresh_RotatesAndRejectsReuse(t *testing.T) {
	s, _, _ := newService()
	if _, err := s.Register(context.Background(), RegisterInput{Name: "Ana Souza", Email: "ana@ex.com", Document: validCPF, Password: "Str0ng@Pass"}); err != nil {
		t.Fatal(err)
	}
	pair, err := s.Login(context.Background(), "ana@ex.com", "Str0ng@Pass")
	if err != nil {
		t.Fatal(err)
	}
	newPair, err := s.Refresh(context.Background(), pair.RefreshToken)
	if err != nil {
		t.Fatalf("refresh should succeed: %v", err)
	}
	if newPair.RefreshToken == pair.RefreshToken {
		t.Error("refresh token must rotate")
	}
	// reuse old -> 401
	_, err = s.Refresh(context.Background(), pair.RefreshToken)
	assertStatus(t, err, 401)
}

func TestList_ManagerScopeForced(t *testing.T) {
	s, _, _ := newService()
	manager := &domuser.User{ID: "mgr", Role: domuser.RoleManager}
	_, _ = s.Create(context.Background(), manager, CreateInput{
		RegisterInput: RegisterInput{Name: "Cli User", Email: "c1@ex.com", Document: validCPF, Password: "Str0ng@Pass"},
		Role:          domuser.RoleClient,
	})
	// a user not created by manager
	other := &domuser.User{ID: "adm", Role: domuser.RoleAdmin}
	_, _ = s.Create(context.Background(), other, CreateInput{
		RegisterInput: RegisterInput{Name: "Cli Two", Email: "c2@ex.com", Document: validCPF2, Password: "Str0ng@Pass"},
		Role:          domuser.RoleClient,
	})
	page, err := s.List(context.Background(), manager, domuser.ListFilter{Limit: 20})
	if err != nil {
		t.Fatal(err)
	}
	for _, u := range page.Data {
		if u.ManagerID == nil || *u.ManagerID != "mgr" {
			t.Errorf("manager should only see own users (RN04), saw %s", u.Email)
		}
	}

	client := &domuser.User{ID: "cli", Role: domuser.RoleClient}
	_, err = s.List(context.Background(), client, domuser.ListFilter{Limit: 20})
	assertStatus(t, err, 403)
}

func TestDelete_ManagerScope(t *testing.T) {
	s, _, _ := newService()
	manager := &domuser.User{ID: "mgr", Role: domuser.RoleManager}
	own, _ := s.Create(context.Background(), manager, CreateInput{
		RegisterInput: RegisterInput{Name: "Cli User", Email: "c1@ex.com", Document: validCPF, Password: "Str0ng@Pass"},
		Role:          domuser.RoleClient,
	})
	admin := &domuser.User{ID: "adm", Role: domuser.RoleAdmin}
	foreign, _ := s.Create(context.Background(), admin, CreateInput{
		RegisterInput: RegisterInput{Name: "Cli Two", Email: "c2@ex.com", Document: validCPF2, Password: "Str0ng@Pass"},
		Role:          domuser.RoleClient,
	})
	// manager deletes own -> ok
	if err := s.Delete(context.Background(), manager, own.ID); err != nil {
		t.Fatalf("manager should delete own user: %v", err)
	}
	// manager deletes foreign -> 404 (anti-enumeration)
	err := s.Delete(context.Background(), manager, foreign.ID)
	assertStatus(t, err, 404)
}

func assertStatus(t *testing.T, err error, want int) {
	t.Helper()
	if err == nil {
		t.Fatalf("expected error with status %d, got nil", want)
	}
	var ae *apperrors.AppError
	if !errors.As(err, &ae) {
		t.Fatalf("expected *apperrors.AppError, got %T: %v", err, err)
	}
	if ae.Status != want {
		t.Fatalf("status = %d, want %d (err: %v)", ae.Status, want, err)
	}
}
