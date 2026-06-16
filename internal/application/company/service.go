package company

import (
	"context"
	"errors"
	"time"

	domcompany "github.com/gwtech/customer-hub-support-backend/internal/domain/company"
	domuser "github.com/gwtech/customer-hub-support-backend/internal/domain/user"
	"github.com/gwtech/customer-hub-support-backend/pkg/apperrors"
	"github.com/gwtech/customer-hub-support-backend/pkg/brdoc"
)

// Service implements the company/branch use cases.
type Service struct {
	repo  domcompany.Repository
	users UserLookup
	now   func() time.Time
}

// NewService wires the company service.
func NewService(repo domcompany.Repository, users UserLookup) *Service {
	return &Service{repo: repo, users: users, now: time.Now}
}

// Input is the create/update payload for companies and branches (shared cadastral
// fields). CompanyID is set only for branches.
type Input struct {
	CompanyID             string
	LegalName             string
	TradeName             string
	CNPJ                  string
	StateRegistration     string
	MunicipalRegistration string
	NIRE                  string
	FoundationDate        *time.Time
	TaxRegime             string
	LegalNature           string
	CompanySize           string
	PrimaryCNAE           string
	SecondaryCNAEs        []string
	ShareCapital          *float64
	RegistrationStatus    string
	Phone                 string
	Email                 string
	Address               domcompany.Address
}

// canWrite reports whether the role may create/update/delete companies.
func canWrite(role domuser.Role) bool {
	return role == domuser.RoleMaster || role == domuser.RoleAdmin || role == domuser.RoleManager
}

func (s *Service) validate(in Input) error {
	if err := brdoc.ValidateCNPJ(in.CNPJ); err != nil {
		return apperrors.Validation("CNPJ inválido").WithDetails(apperrors.FieldIssue{Field: "cnpj", Issue: "invalid"})
	}
	if err := domcompany.ValidateCadastral(
		in.LegalName, domcompany.TaxRegime(in.TaxRegime), domcompany.RegistrationStatus(in.RegistrationStatus),
		domcompany.CompanySize(in.CompanySize), in.PrimaryCNAE, in.SecondaryCNAEs,
		in.ShareCapital, in.FoundationDate, in.Address, s.now(),
	); err != nil {
		return apperrors.Validation(err.Error())
	}
	return nil
}

func (in Input) toCompany() *domcompany.Company {
	return &domcompany.Company{
		LegalName: in.LegalName, TradeName: in.TradeName, CNPJ: brdoc.NormalizeDigits(in.CNPJ),
		StateRegistration: in.StateRegistration, MunicipalRegistration: in.MunicipalRegistration,
		NIRE: in.NIRE, FoundationDate: in.FoundationDate, TaxRegime: domcompany.TaxRegime(in.TaxRegime),
		LegalNature: in.LegalNature, CompanySize: domcompany.CompanySize(in.CompanySize),
		PrimaryCNAE: in.PrimaryCNAE, SecondaryCNAEs: in.SecondaryCNAEs, ShareCapital: in.ShareCapital,
		RegistrationStatus: domcompany.RegistrationStatus(in.RegistrationStatus), Phone: in.Phone,
		Email: in.Email, Address: in.Address,
	}
}

// CreateCompany creates a matriz and auto-links the creator (RN01).
func (s *Service) CreateCompany(ctx context.Context, caller *domuser.User, in Input) (*domcompany.Company, error) {
	if !canWrite(caller.Role) {
		return nil, apperrors.Forbidden("seu papel não pode criar empresas")
	}
	if err := s.validate(in); err != nil {
		return nil, err
	}
	c := in.toCompany()
	if err := s.repo.CreateCompany(ctx, c, caller.ID); err != nil {
		return nil, mapErr(err)
	}
	return c, nil
}

// GetCompany returns a company the caller may see (manager must be linked, RN02).
func (s *Service) GetCompany(ctx context.Context, caller *domuser.User, id string) (*domcompany.Company, error) {
	c, err := s.repo.GetCompany(ctx, id)
	if err != nil {
		return nil, apperrors.NotFound("")
	}
	if err := s.assertCompanyScope(ctx, caller, id); err != nil {
		return nil, err
	}
	return c, nil
}

// ListCompanies lists companies; managers are scoped to their links (RN02).
func (s *Service) ListCompanies(ctx context.Context, caller *domuser.User, f domcompany.ListFilter) (*domcompany.CompanyPage, error) {
	if !canWrite(caller.Role) {
		return nil, apperrors.Forbidden("seu papel não pode listar empresas")
	}
	if caller.Role == domuser.RoleManager {
		f.ScopedUserID = caller.ID
	}
	page, err := s.repo.ListCompanies(ctx, f)
	if err != nil {
		return nil, apperrors.Internal(err)
	}
	return page, nil
}

// UpdateCompany mutates a company under scope; managers cannot change the CNPJ
// (RN09).
func (s *Service) UpdateCompany(ctx context.Context, caller *domuser.User, id string, in Input) (*domcompany.Company, error) {
	if !canWrite(caller.Role) {
		return nil, apperrors.Forbidden("seu papel não pode atualizar empresas")
	}
	existing, err := s.repo.GetCompany(ctx, id)
	if err != nil {
		return nil, apperrors.NotFound("")
	}
	if err := s.assertCompanyScope(ctx, caller, id); err != nil {
		return nil, err
	}
	if err := s.validate(in); err != nil {
		return nil, err
	}
	c := in.toCompany()
	c.ID = id
	// RN09: only master/admin may change the CNPJ.
	if caller.Role == domuser.RoleManager {
		c.CNPJ = existing.CNPJ
	}
	if err := s.repo.UpdateCompany(ctx, c); err != nil {
		return nil, mapErr(err)
	}
	return s.repo.GetCompany(ctx, id)
}

// DeleteCompany soft-deletes a company and cascades to its branches (RN04).
func (s *Service) DeleteCompany(ctx context.Context, caller *domuser.User, id string) error {
	if !canWrite(caller.Role) {
		return apperrors.Forbidden("seu papel não pode remover empresas")
	}
	if _, err := s.repo.GetCompany(ctx, id); err != nil {
		return apperrors.NotFound("")
	}
	if err := s.assertCompanyScope(ctx, caller, id); err != nil {
		return err
	}
	if err := s.repo.SoftDeleteCompanyCascade(ctx, id, s.now()); err != nil {
		return mapErr(err)
	}
	return nil
}

// CreateBranch creates a filial under an active matriz the caller can access.
func (s *Service) CreateBranch(ctx context.Context, caller *domuser.User, in Input) (*domcompany.Branch, error) {
	if !canWrite(caller.Role) {
		return nil, apperrors.Forbidden("seu papel não pode criar filiais")
	}
	if in.CompanyID == "" {
		return nil, apperrors.Validation("company_id é obrigatório")
	}
	if err := s.assertCompanyScope(ctx, caller, in.CompanyID); err != nil {
		return nil, err
	}
	if err := s.validate(in); err != nil {
		return nil, err
	}
	c := in.toCompany()
	b := &domcompany.Branch{
		CompanyID: in.CompanyID, LegalName: c.LegalName, TradeName: c.TradeName, CNPJ: c.CNPJ,
		StateRegistration: c.StateRegistration, MunicipalRegistration: c.MunicipalRegistration,
		NIRE: c.NIRE, FoundationDate: c.FoundationDate, TaxRegime: c.TaxRegime, LegalNature: c.LegalNature,
		CompanySize: c.CompanySize, PrimaryCNAE: c.PrimaryCNAE, SecondaryCNAEs: c.SecondaryCNAEs,
		ShareCapital: c.ShareCapital, RegistrationStatus: c.RegistrationStatus, Phone: c.Phone,
		Email: c.Email, Address: c.Address,
	}
	if err := s.repo.CreateBranch(ctx, b, caller.ID); err != nil {
		return nil, mapErr(err)
	}
	return b, nil
}

// ListBranches lists branches; managers are scoped (RN02). Optional company_id filter.
func (s *Service) ListBranches(ctx context.Context, caller *domuser.User, f domcompany.ListFilter) (*domcompany.BranchPage, error) {
	if !canWrite(caller.Role) {
		return nil, apperrors.Forbidden("seu papel não pode listar filiais")
	}
	if caller.Role == domuser.RoleManager {
		f.ScopedUserID = caller.ID
	}
	page, err := s.repo.ListBranches(ctx, f)
	if err != nil {
		return nil, apperrors.Internal(err)
	}
	return page, nil
}

// LinkUsers links master/admin/manager users to a company (RN06).
func (s *Service) LinkUsers(ctx context.Context, caller *domuser.User, companyID string, userIDs []string) ([]domcompany.UserCompanyLink, error) {
	if !canWrite(caller.Role) {
		return nil, apperrors.Forbidden("seu papel não pode gerenciar vínculos")
	}
	if _, err := s.repo.GetCompany(ctx, companyID); err != nil {
		return nil, apperrors.NotFound("")
	}
	if err := s.assertCompanyScope(ctx, caller, companyID); err != nil {
		return nil, err
	}
	var links []domcompany.UserCompanyLink
	for _, uid := range userIDs {
		u, err := s.users.GetByID(ctx, uid)
		if err != nil || !u.Active {
			return nil, apperrors.Validation("usuário inexistente ou inativo")
		}
		if u.Role == domuser.RoleClient {
			return nil, apperrors.Validation("client não pode ser vinculado em user_companies (RN06)")
		}
		l, err := s.repo.LinkUser(ctx, companyID, uid)
		if err != nil {
			if errors.Is(err, domcompany.ErrLinkExists) {
				return nil, apperrors.Conflict("vínculo já existe")
			}
			return nil, apperrors.Internal(err)
		}
		links = append(links, *l)
	}
	return links, nil
}

// ListCompanyUsers lists the users linked to a company.
func (s *Service) ListCompanyUsers(ctx context.Context, caller *domuser.User, companyID string) ([]domcompany.UserCompanyLink, error) {
	if err := s.assertCompanyScope(ctx, caller, companyID); err != nil {
		return nil, err
	}
	links, err := s.repo.ListCompanyUsers(ctx, companyID)
	if err != nil {
		return nil, apperrors.Internal(err)
	}
	return links, nil
}

// UnlinkUser removes a user link from a company.
func (s *Service) UnlinkUser(ctx context.Context, caller *domuser.User, companyID, userID string) error {
	if !canWrite(caller.Role) {
		return apperrors.Forbidden("seu papel não pode gerenciar vínculos")
	}
	if err := s.assertCompanyScope(ctx, caller, companyID); err != nil {
		return err
	}
	if err := s.repo.UnlinkUser(ctx, companyID, userID); err != nil {
		if errors.Is(err, domcompany.ErrNotFound) {
			return apperrors.NotFound("")
		}
		return apperrors.Internal(err)
	}
	return nil
}

// ListClientCompanies lists the companies linked to a client. The client itself
// may only query its own id (RN07, anti-enumeration).
func (s *Service) ListClientCompanies(ctx context.Context, caller *domuser.User, clientID string) (*domcompany.CompanyPage, error) {
	if caller.Role == domuser.RoleClient && caller.ID != clientID {
		return nil, apperrors.NotFound("")
	}
	page, err := s.repo.ListClientCompanies(ctx, clientID)
	if err != nil {
		return nil, apperrors.Internal(err)
	}
	return page, nil
}

// assertCompanyScope enforces RN02: a manager may only act on companies it is
// linked to. master/admin have full access. Out of scope returns a uniform 404.
func (s *Service) assertCompanyScope(ctx context.Context, caller *domuser.User, companyID string) error {
	if caller.Role == domuser.RoleMaster || caller.Role == domuser.RoleAdmin {
		return nil
	}
	if caller.Role != domuser.RoleManager {
		return apperrors.Forbidden("sem permissão")
	}
	linked, err := s.repo.UserLinkedToCompany(ctx, caller.ID, companyID)
	if err != nil {
		return apperrors.Internal(err)
	}
	if !linked {
		return apperrors.NotFound("") // anti-enumeration
	}
	return nil
}

func mapErr(err error) error {
	switch {
	case errors.Is(err, domcompany.ErrCNPJTaken):
		return apperrors.Conflict("CNPJ já cadastrado entre registros ativos")
	case errors.Is(err, domcompany.ErrMatrizClosed):
		return apperrors.NotFound("matriz inexistente ou inativa")
	case errors.Is(err, domcompany.ErrNotFound):
		return apperrors.NotFound("")
	case err != nil:
		return apperrors.Internal(err)
	}
	return nil
}
