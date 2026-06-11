package company

import (
	"context"
	"fmt"
	"time"

	"github.com/customer-hub/support-backend/internal/domain/company"
	"github.com/customer-hub/support-backend/internal/domain/user"
	"github.com/customer-hub/support-backend/pkg/apperrors"
	"github.com/customer-hub/support-backend/pkg/validator"
	"github.com/google/uuid"
)

type Requester struct {
	UserID    uuid.UUID
	CompanyID uuid.UUID
	Role      user.Role
}

type CreateInput struct {
	Type               company.Type
	ParentCompanyID    *uuid.UUID
	CNPJ               string
	RazaoSocial        string
	NomeFantasia       string
	InscricaoEstadual  string
	InscricaoMunicipal string
	EmailContato       string
	Telefone           string
	Address            company.Address
}

type UpdateInput struct {
	RazaoSocial        string
	NomeFantasia       string
	InscricaoEstadual  string
	InscricaoMunicipal string
	EmailContato       string
	Telefone           string
	Address            company.Address
}

type UseCase struct {
	repo company.Repository
}

func NewUseCase(repo company.Repository) *UseCase {
	return &UseCase{repo: repo}
}

func (uc *UseCase) Create(ctx context.Context, in CreateInput, req Requester) (*company.Company, error) {
	if err := uc.validateCreatePermission(ctx, in, req); err != nil {
		return nil, err
	}
	if !validator.ValidateCNPJ(in.CNPJ) {
		return nil, fmt.Errorf("%w: invalid cnpj", apperrors.ErrValidation)
	}
	existing, _ := uc.repo.GetByCNPJ(ctx, validator.OnlyDigits(in.CNPJ))
	if existing != nil {
		return nil, fmt.Errorf("%w: cnpj already registered", apperrors.ErrConflict)
	}
	now := time.Now().UTC()
	c := &company.Company{
		ID:                 uuid.New(),
		Type:               in.Type,
		ParentCompanyID:    in.ParentCompanyID,
		CNPJ:               validator.OnlyDigits(in.CNPJ),
		RazaoSocial:        in.RazaoSocial,
		NomeFantasia:       in.NomeFantasia,
		InscricaoEstadual:  in.InscricaoEstadual,
		InscricaoMunicipal: in.InscricaoMunicipal,
		EmailContato:       in.EmailContato,
		Telefone:           in.Telefone,
		Address:            in.Address,
		Active:             true,
		CreatedAt:          now,
		UpdatedAt:          now,
	}
	return c, uc.repo.Create(ctx, c)
}

func (uc *UseCase) Get(ctx context.Context, id uuid.UUID, req Requester) (*company.Company, error) {
	c, err := uc.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if err := uc.validateReadPermission(ctx, c, req); err != nil {
		return nil, err
	}
	return c, nil
}

func (uc *UseCase) List(ctx context.Context, filter company.Filter, req Requester) ([]*company.Company, int, error) {
	switch req.Role {
	case user.RoleMaster:
		// no restriction
	case user.RoleAdmin:
		filter.CompanyID = &req.CompanyID
	default:
		return nil, 0, apperrors.ErrForbidden
	}
	active := true
	if req.Role != user.RoleMaster {
		filter.Active = &active
	}
	return uc.repo.List(ctx, filter)
}

func (uc *UseCase) Update(ctx context.Context, id uuid.UUID, in UpdateInput, req Requester) (*company.Company, error) {
	c, err := uc.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if err := uc.validateWritePermission(ctx, c, req); err != nil {
		return nil, err
	}
	c.RazaoSocial = in.RazaoSocial
	c.NomeFantasia = in.NomeFantasia
	c.InscricaoEstadual = in.InscricaoEstadual
	c.InscricaoMunicipal = in.InscricaoMunicipal
	c.EmailContato = in.EmailContato
	c.Telefone = in.Telefone
	c.Address = in.Address
	return c, uc.repo.Update(ctx, c)
}

func (uc *UseCase) Delete(ctx context.Context, id uuid.UUID, req Requester) error {
	if req.Role != user.RoleMaster {
		return apperrors.ErrForbidden
	}
	return uc.repo.SoftDelete(ctx, id)
}

func (uc *UseCase) validateCreatePermission(ctx context.Context, in CreateInput, req Requester) error {
	switch req.Role {
	case user.RoleMaster:
		if in.Type == company.TypeFilial && in.ParentCompanyID != nil {
			ok, err := uc.repo.ExistsActiveMatriz(ctx, *in.ParentCompanyID)
			if err != nil {
				return err
			}
			if !ok {
				return fmt.Errorf("%w: parent company not found or not active matriz", apperrors.ErrValidation)
			}
		}
	case user.RoleAdmin:
		if in.Type == company.TypeMatriz {
			return fmt.Errorf("%w: admin cannot create headquarters", apperrors.ErrForbidden)
		}
		if in.ParentCompanyID == nil {
			return fmt.Errorf("%w: parent_company_id required for filial", apperrors.ErrValidation)
		}
		hierarchyIDs, err := uc.repo.GetHierarchyIDs(ctx, req.CompanyID)
		if err != nil {
			return err
		}
		allowed := false
		for _, id := range hierarchyIDs {
			if id == *in.ParentCompanyID {
				allowed = true
				break
			}
		}
		if !allowed {
			return fmt.Errorf("%w: parent company not in admin hierarchy", apperrors.ErrForbidden)
		}
	default:
		return apperrors.ErrForbidden
	}
	return nil
}

func (uc *UseCase) validateReadPermission(ctx context.Context, c *company.Company, req Requester) error {
	if req.Role == user.RoleMaster {
		return nil
	}
	if req.Role == user.RoleAdmin || req.Role == user.RoleManager {
		if c.ID == req.CompanyID {
			return nil
		}
		ids, err := uc.repo.GetHierarchyIDs(ctx, req.CompanyID)
		if err != nil {
			return err
		}
		for _, id := range ids {
			if id == c.ID {
				return nil
			}
		}
	}
	return apperrors.ErrForbidden
}

func (uc *UseCase) validateWritePermission(ctx context.Context, c *company.Company, req Requester) error {
	if req.Role == user.RoleMaster {
		return nil
	}
	if req.Role == user.RoleAdmin {
		ids, err := uc.repo.GetHierarchyIDs(ctx, req.CompanyID)
		if err != nil {
			return err
		}
		for _, id := range ids {
			if id == c.ID {
				return nil
			}
		}
	}
	return apperrors.ErrForbidden
}
