package company

//go:generate mockgen -source=repository.go -destination=mock/mock_repository.go -package=mock

import (
	"context"

	"github.com/google/uuid"
)

type Filter struct {
	Active    *bool
	CompanyID *uuid.UUID
	Page      int
	Limit     int
}

type Repository interface {
	Create(ctx context.Context, c *Company) error
	GetByID(ctx context.Context, id uuid.UUID) (*Company, error)
	GetByCNPJ(ctx context.Context, cnpj string) (*Company, error)
	List(ctx context.Context, filter Filter) ([]*Company, int, error)
	Update(ctx context.Context, c *Company) error
	SoftDelete(ctx context.Context, id uuid.UUID) error
	ExistsActiveMatriz(ctx context.Context, id uuid.UUID) (bool, error)
	GetHierarchyIDs(ctx context.Context, matrizID uuid.UUID) ([]uuid.UUID, error)
}
