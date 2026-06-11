package registry

import (
	"context"
	"fmt"
	"time"

	"github.com/customer-hub/support-backend/internal/domain/company"
	"github.com/customer-hub/support-backend/internal/domain/user"
	"github.com/customer-hub/support-backend/pkg/apperrors"
	"github.com/customer-hub/support-backend/pkg/crypto"
	"github.com/customer-hub/support-backend/pkg/validator"
	"github.com/google/uuid"
)

type Transactor interface {
	RunInTransaction(ctx context.Context, fn func(ctx context.Context) error) error
}

type Input struct {
	Company CompanyInput
	Admin   AdminInput
}

type CompanyInput struct {
	CNPJ               string
	RazaoSocial        string
	NomeFantasia       string
	InscricaoEstadual  string
	InscricaoMunicipal string
	EmailContato       string
	Telefone           string
	Address            company.Address
}

type AdminInput struct {
	Email    string
	Document string
	Password string
}

type Output struct {
	Company *company.Company
	User    *user.User
}

type UseCase struct {
	companyRepo company.Repository
	userRepo    user.Repository
	transactor  Transactor
}

func NewUseCase(cr company.Repository, ur user.Repository, tx Transactor) *UseCase {
	return &UseCase{companyRepo: cr, userRepo: ur, transactor: tx}
}

func (uc *UseCase) Register(ctx context.Context, in Input) (*Output, error) {
	if !validator.ValidateCNPJ(in.Company.CNPJ) {
		return nil, fmt.Errorf("%w: invalid cnpj", apperrors.ErrValidation)
	}
	if !validator.ValidateDocument(in.Admin.Document) {
		return nil, fmt.Errorf("%w: invalid document", apperrors.ErrValidation)
	}
	existing, _ := uc.companyRepo.GetByCNPJ(ctx, validator.OnlyDigits(in.Company.CNPJ))
	if existing != nil {
		return nil, fmt.Errorf("%w: cnpj already registered", apperrors.ErrConflict)
	}
	existingUser, _ := uc.userRepo.GetByEmail(ctx, in.Admin.Email)
	if existingUser != nil {
		return nil, fmt.Errorf("%w: email already registered", apperrors.ErrConflict)
	}

	hash, err := crypto.HashPassword(in.Admin.Password)
	if err != nil {
		return nil, err
	}

	now := time.Now().UTC()
	c := &company.Company{
		ID:                 uuid.New(),
		Type:               company.TypeMatriz,
		CNPJ:               validator.OnlyDigits(in.Company.CNPJ),
		RazaoSocial:        in.Company.RazaoSocial,
		NomeFantasia:       in.Company.NomeFantasia,
		InscricaoEstadual:  in.Company.InscricaoEstadual,
		InscricaoMunicipal: in.Company.InscricaoMunicipal,
		EmailContato:       in.Company.EmailContato,
		Telefone:           in.Company.Telefone,
		Address:            in.Company.Address,
		Active:             true,
		CreatedAt:          now,
		UpdatedAt:          now,
	}
	u := &user.User{
		ID:           uuid.New(),
		Email:        in.Admin.Email,
		Document:     validator.OnlyDigits(in.Admin.Document),
		PasswordHash: hash,
		Role:         user.RoleManager,
		CompanyID:    c.ID,
		Active:       true,
		CreatedAt:    now,
		UpdatedAt:    now,
	}

	out := &Output{Company: c, User: u}
	err = uc.transactor.RunInTransaction(ctx, func(txCtx context.Context) error {
		if err := uc.companyRepo.Create(txCtx, c); err != nil {
			return err
		}
		return uc.userRepo.Create(txCtx, u)
	})
	return out, err
}
