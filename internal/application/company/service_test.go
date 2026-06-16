package company

import (
	"context"
	"errors"
	"testing"
	"time"

	domcompany "github.com/gwtech/customer-hub-support-backend/internal/domain/company"
	domuser "github.com/gwtech/customer-hub-support-backend/internal/domain/user"
	"github.com/gwtech/customer-hub-support-backend/pkg/apperrors"
)

type fakeRepo struct {
	companies map[string]*domcompany.Company
	links     map[string]bool // key: userID|companyID
	seq       int
}

func newFakeRepo() *fakeRepo {
	return &fakeRepo{companies: map[string]*domcompany.Company{}, links: map[string]bool{}}
}

func (f *fakeRepo) CreateCompany(_ context.Context, c *domcompany.Company, creator string) error {
	for _, ex := range f.companies {
		if ex.CNPJ == c.CNPJ && ex.Active {
			return domcompany.ErrCNPJTaken
		}
	}
	f.seq++
	c.ID = string(rune('a' + f.seq))
	c.Active = true
	c.CreatedBy = creator
	c.CreatedAt = time.Now()
	cp := *c
	f.companies[c.ID] = &cp
	f.links[creator+"|"+c.ID] = true
	return nil
}
func (f *fakeRepo) GetCompany(_ context.Context, id string) (*domcompany.Company, error) {
	if c, ok := f.companies[id]; ok {
		cp := *c
		return &cp, nil
	}
	return nil, domcompany.ErrNotFound
}
func (f *fakeRepo) ListCompanies(_ context.Context, ff domcompany.ListFilter) (*domcompany.CompanyPage, error) {
	var out []domcompany.Company
	for _, c := range f.companies {
		if ff.ScopedUserID != "" && !f.links[ff.ScopedUserID+"|"+c.ID] {
			continue
		}
		out = append(out, *c)
	}
	return &domcompany.CompanyPage{Data: out, Total: len(out)}, nil
}
func (f *fakeRepo) UpdateCompany(_ context.Context, c *domcompany.Company) error {
	if _, ok := f.companies[c.ID]; !ok {
		return domcompany.ErrNotFound
	}
	cp := *c
	f.companies[c.ID] = &cp
	return nil
}
func (f *fakeRepo) SoftDeleteCompanyCascade(_ context.Context, id string, now time.Time) error {
	c, ok := f.companies[id]
	if !ok {
		return domcompany.ErrNotFound
	}
	c.Active = false
	return nil
}
func (f *fakeRepo) UserLinkedToCompany(_ context.Context, u, c string) (bool, error) {
	return f.links[u+"|"+c], nil
}
func (f *fakeRepo) CreateBranch(_ context.Context, b *domcompany.Branch, creator string) error {
	c, ok := f.companies[b.CompanyID]
	if !ok || !c.Active {
		return domcompany.ErrMatrizClosed
	}
	b.ID = "branch1"
	b.Active = true
	return nil
}
func (f *fakeRepo) GetBranch(_ context.Context, id string) (*domcompany.Branch, error) {
	return nil, domcompany.ErrNotFound
}
func (f *fakeRepo) ListBranches(_ context.Context, ff domcompany.ListFilter) (*domcompany.BranchPage, error) {
	return &domcompany.BranchPage{}, nil
}
func (f *fakeRepo) UpdateBranch(_ context.Context, b *domcompany.Branch) error { return nil }
func (f *fakeRepo) SoftDeleteBranch(_ context.Context, id string, now time.Time) error {
	return nil
}
func (f *fakeRepo) ListCompanyUsers(_ context.Context, c string) ([]domcompany.UserCompanyLink, error) {
	return nil, nil
}
func (f *fakeRepo) LinkUser(_ context.Context, c, u string) (*domcompany.UserCompanyLink, error) {
	key := u + "|" + c
	if f.links[key] {
		return nil, domcompany.ErrLinkExists
	}
	f.links[key] = true
	return &domcompany.UserCompanyLink{UserID: u, CompanyID: &c}, nil
}
func (f *fakeRepo) UnlinkUser(_ context.Context, c, u string) error { return nil }
func (f *fakeRepo) ListClientCompanies(_ context.Context, c string) (*domcompany.CompanyPage, error) {
	return &domcompany.CompanyPage{}, nil
}

type fakeUsers struct{ users map[string]*domuser.User }

func (f fakeUsers) GetByID(_ context.Context, id string) (*domuser.User, error) {
	if u, ok := f.users[id]; ok {
		return u, nil
	}
	return nil, domuser.ErrNotFound
}

func validInput() Input {
	return Input{
		LegalName: "Acme Indústria LTDA", CNPJ: "12345678000195", TaxRegime: "lucro_presumido",
		PrimaryCNAE: "2599301", RegistrationStatus: "ativa",
		Address: domcompany.Address{
			ZipCode: "01310930", Street: "Av. Paulista", Number: "1000",
			District: "Bela Vista", City: "São Paulo", State: "SP", Country: "BR",
		},
	}
}

func newSvc() (*Service, *fakeRepo) {
	repo := newFakeRepo()
	users := fakeUsers{users: map[string]*domuser.User{}}
	return NewService(repo, users), repo
}

func TestCreateCompany_ClientForbidden(t *testing.T) {
	s, _ := newSvc()
	client := &domuser.User{ID: "c", Role: domuser.RoleClient}
	_, err := s.CreateCompany(context.Background(), client, validInput())
	assertStatus(t, err, 403)
}

func TestCreateCompany_InvalidCNPJ(t *testing.T) {
	s, _ := newSvc()
	admin := &domuser.User{ID: "a", Role: domuser.RoleAdmin}
	in := validInput()
	in.CNPJ = "12345678000190" // bad check digit
	_, err := s.CreateCompany(context.Background(), admin, in)
	assertStatus(t, err, 422)
}

func TestCreateCompany_DuplicateCNPJConflict(t *testing.T) {
	s, _ := newSvc()
	admin := &domuser.User{ID: "a", Role: domuser.RoleAdmin}
	if _, err := s.CreateCompany(context.Background(), admin, validInput()); err != nil {
		t.Fatal(err)
	}
	_, err := s.CreateCompany(context.Background(), admin, validInput())
	assertStatus(t, err, 409)
}

func TestManagerScope(t *testing.T) {
	s, repo := newSvc()
	manager := &domuser.User{ID: "mgr", Role: domuser.RoleManager}
	// manager creates -> auto-linked, can read
	c, err := s.CreateCompany(context.Background(), manager, validInput())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.GetCompany(context.Background(), manager, c.ID); err != nil {
		t.Errorf("manager should read own linked company: %v", err)
	}
	// a foreign company the manager is not linked to -> 404
	foreign := &domcompany.Company{ID: "zz", Active: true, CNPJ: "11222333000181"}
	repo.companies["zz"] = foreign
	_, err = s.GetCompany(context.Background(), manager, "zz")
	assertStatus(t, err, 404)
}

func TestManagerCannotChangeCNPJ(t *testing.T) {
	s, _ := newSvc()
	manager := &domuser.User{ID: "mgr", Role: domuser.RoleManager}
	c, _ := s.CreateCompany(context.Background(), manager, validInput())
	in := validInput()
	in.CNPJ = "11222333000181"
	updated, err := s.UpdateCompany(context.Background(), manager, c.ID, in)
	if err != nil {
		t.Fatal(err)
	}
	if updated.CNPJ != "12345678000195" {
		t.Errorf("manager must not change CNPJ (RN09), got %s", updated.CNPJ)
	}
}

func TestLinkUsers_RejectsClient(t *testing.T) {
	repo := newFakeRepo()
	users := fakeUsers{users: map[string]*domuser.User{
		"cli": {ID: "cli", Role: domuser.RoleClient, Active: true},
	}}
	s := NewService(repo, users)
	admin := &domuser.User{ID: "a", Role: domuser.RoleAdmin}
	c, _ := s.CreateCompany(context.Background(), admin, validInput())
	_, err := s.LinkUsers(context.Background(), admin, c.ID, []string{"cli"})
	assertStatus(t, err, 422)
}

func TestClientCompanies_OwnOnly(t *testing.T) {
	s, _ := newSvc()
	client := &domuser.User{ID: "c1", Role: domuser.RoleClient}
	if _, err := s.ListClientCompanies(context.Background(), client, "c1"); err != nil {
		t.Errorf("client should query own companies: %v", err)
	}
	_, err := s.ListClientCompanies(context.Background(), client, "other")
	assertStatus(t, err, 404)
}

func assertStatus(t *testing.T, err error, want int) {
	t.Helper()
	if err == nil {
		t.Fatalf("expected error %d, got nil", want)
	}
	var ae *apperrors.AppError
	if !errors.As(err, &ae) {
		t.Fatalf("expected AppError, got %T", err)
	}
	if ae.Status != want {
		t.Fatalf("status = %d, want %d", ae.Status, want)
	}
}
