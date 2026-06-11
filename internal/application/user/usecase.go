package user

import (
	"context"
	"fmt"
	"time"

	"github.com/customer-hub/support-backend/internal/domain/user"
	"github.com/customer-hub/support-backend/pkg/apperrors"
	"github.com/customer-hub/support-backend/pkg/crypto"
	"github.com/customer-hub/support-backend/pkg/validator"
	"github.com/google/uuid"
)

type Requester struct {
	UserID    uuid.UUID
	CompanyID uuid.UUID
	Role      user.Role
}

type CreateInput struct {
	Email        string
	Document     string
	Password     string
	Role         user.Role
	CompanyID    uuid.UUID
	ParentUserID *uuid.UUID
}

type UpdateInput struct {
	Email    string
	Document string
	Password string
}

type UseCase struct {
	repo user.Repository
}

func NewUseCase(repo user.Repository) *UseCase {
	return &UseCase{repo: repo}
}

func (uc *UseCase) Create(ctx context.Context, in CreateInput, req Requester) (*user.User, error) {
	if err := uc.validateCreatePermission(in.Role, req); err != nil {
		return nil, err
	}
	if !validator.ValidateDocument(in.Document) {
		return nil, fmt.Errorf("%w: invalid document", apperrors.ErrValidation)
	}
	hash, err := crypto.HashPassword(in.Password)
	if err != nil {
		return nil, err
	}
	now := time.Now().UTC()
	u := &user.User{
		ID:           uuid.New(),
		Email:        in.Email,
		Document:     validator.OnlyDigits(in.Document),
		PasswordHash: hash,
		Role:         in.Role,
		CompanyID:    in.CompanyID,
		ParentUserID: in.ParentUserID,
		Active:       true,
		CreatedAt:    now,
		UpdatedAt:    now,
	}
	return u, uc.repo.Create(ctx, u)
}

func (uc *UseCase) Get(ctx context.Context, id uuid.UUID, req Requester) (*user.User, error) {
	u, err := uc.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if err := uc.validateReadPermission(u, req); err != nil {
		return nil, err
	}
	return u, nil
}

func (uc *UseCase) List(ctx context.Context, filter user.Filter, req Requester) ([]*user.User, int, error) {
	switch req.Role {
	case user.RoleMaster:
		// no restriction
	case user.RoleAdmin, user.RoleManager:
		filter.CompanyID = &req.CompanyID
		active := true
		filter.Active = &active
	default:
		return nil, 0, apperrors.ErrForbidden
	}
	return uc.repo.List(ctx, filter)
}

func (uc *UseCase) Update(ctx context.Context, id uuid.UUID, in UpdateInput, req Requester) (*user.User, error) {
	u, err := uc.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if err := uc.validateUpdatePermission(u, req); err != nil {
		return nil, err
	}
	if in.Email != "" {
		u.Email = in.Email
	}
	if in.Document != "" && validator.ValidateDocument(in.Document) {
		u.Document = validator.OnlyDigits(in.Document)
	}
	if in.Password != "" {
		hash, err := crypto.HashPassword(in.Password)
		if err != nil {
			return nil, err
		}
		u.PasswordHash = hash
	}
	return u, uc.repo.Update(ctx, u)
}

func (uc *UseCase) Delete(ctx context.Context, id uuid.UUID, req Requester) error {
	if req.Role != user.RoleMaster && req.Role != user.RoleAdmin {
		return apperrors.ErrForbidden
	}
	u, err := uc.repo.GetByID(ctx, id)
	if err != nil {
		return err
	}
	if req.Role == user.RoleAdmin && u.CompanyID != req.CompanyID {
		return apperrors.ErrForbidden
	}
	return uc.repo.SoftDelete(ctx, id)
}

func (uc *UseCase) validateCreatePermission(targetRole user.Role, req Requester) error {
	switch req.Role {
	case user.RoleMaster:
		return nil
	case user.RoleAdmin:
		if targetRole == user.RoleMaster || targetRole == user.RoleAdmin {
			return fmt.Errorf("%w: admin cannot assign role admin or master", apperrors.ErrForbidden)
		}
		return nil
	default:
		return apperrors.ErrForbidden
	}
}

func (uc *UseCase) validateReadPermission(u *user.User, req Requester) error {
	switch req.Role {
	case user.RoleMaster:
		return nil
	case user.RoleAdmin, user.RoleManager:
		if u.CompanyID == req.CompanyID {
			return nil
		}
	case user.RoleSingleUser:
		if u.ID == req.UserID {
			return nil
		}
	}
	return apperrors.ErrForbidden
}

func (uc *UseCase) validateUpdatePermission(u *user.User, req Requester) error {
	switch req.Role {
	case user.RoleMaster:
		return nil
	case user.RoleAdmin:
		if u.CompanyID == req.CompanyID {
			return nil
		}
	case user.RoleManager, user.RoleSingleUser:
		if u.ID == req.UserID {
			return nil
		}
	}
	return apperrors.ErrForbidden
}
