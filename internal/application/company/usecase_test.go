package company_test

import (
	"context"
	"errors"
	"testing"

	appcompany "github.com/customer-hub/support-backend/internal/application/company"
	"github.com/customer-hub/support-backend/internal/domain/company"
	companymock "github.com/customer-hub/support-backend/internal/domain/company/mock"
	"github.com/customer-hub/support-backend/internal/domain/user"
	"github.com/customer-hub/support-backend/pkg/apperrors"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
)

func TestCreate_MasterCreatesMatriz(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	repo := companymock.NewMockRepository(ctrl)
	uc := appcompany.NewUseCase(repo)

	req := appcompany.Requester{Role: user.RoleMaster, CompanyID: uuid.New()}
	in := appcompany.CreateInput{
		Type:         company.TypeMatriz,
		CNPJ:         "11222333000181",
		RazaoSocial:  "Test Corp",
		EmailContato: "test@test.com",
	}

	repo.EXPECT().GetByCNPJ(gomock.Any(), "11222333000181").Return(nil, apperrors.ErrNotFound)
	repo.EXPECT().Create(gomock.Any(), gomock.Any()).Return(nil)

	c, err := uc.Create(context.Background(), in, req)
	require.NoError(t, err)
	assert.Equal(t, company.TypeMatriz, c.Type)
	assert.True(t, c.Active)
}

func TestCreate_AdminTriesMatriz_Forbidden(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	repo := companymock.NewMockRepository(ctrl)
	uc := appcompany.NewUseCase(repo)

	req := appcompany.Requester{Role: user.RoleAdmin, CompanyID: uuid.New()}
	in := appcompany.CreateInput{Type: company.TypeMatriz, CNPJ: "11222333000181"}

	_, err := uc.Create(context.Background(), in, req)
	require.Error(t, err)
	assert.True(t, errors.Is(err, apperrors.ErrForbidden))
}

func TestCreate_AdminCreatesFilial_Success(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	repo := companymock.NewMockRepository(ctrl)
	uc := appcompany.NewUseCase(repo)

	matrizID := uuid.New()
	req := appcompany.Requester{Role: user.RoleAdmin, CompanyID: matrizID}
	in := appcompany.CreateInput{
		Type:            company.TypeFilial,
		ParentCompanyID: &matrizID,
		CNPJ:            "11222333000181",
		RazaoSocial:     "Filial Corp",
		EmailContato:    "filial@test.com",
	}

	repo.EXPECT().GetHierarchyIDs(gomock.Any(), matrizID).Return([]uuid.UUID{matrizID}, nil)
	repo.EXPECT().GetByCNPJ(gomock.Any(), "11222333000181").Return(nil, apperrors.ErrNotFound)
	repo.EXPECT().Create(gomock.Any(), gomock.Any()).Return(nil)

	c, err := uc.Create(context.Background(), in, req)
	require.NoError(t, err)
	assert.Equal(t, company.TypeFilial, c.Type)
}

func TestCreate_InvalidCNPJ(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	repo := companymock.NewMockRepository(ctrl)
	uc := appcompany.NewUseCase(repo)

	req := appcompany.Requester{Role: user.RoleMaster}
	in := appcompany.CreateInput{Type: company.TypeMatriz, CNPJ: "00000000000000"}

	_, err := uc.Create(context.Background(), in, req)
	require.Error(t, err)
	assert.True(t, errors.Is(err, apperrors.ErrValidation))
}

func TestCreate_DuplicateCNPJ(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	repo := companymock.NewMockRepository(ctrl)
	uc := appcompany.NewUseCase(repo)

	req := appcompany.Requester{Role: user.RoleMaster}
	in := appcompany.CreateInput{Type: company.TypeMatriz, CNPJ: "11222333000181", EmailContato: "x@x.com"}

	existing := &company.Company{ID: uuid.New(), CNPJ: "11222333000181"}
	repo.EXPECT().GetByCNPJ(gomock.Any(), "11222333000181").Return(existing, nil)

	_, err := uc.Create(context.Background(), in, req)
	require.Error(t, err)
	assert.True(t, errors.Is(err, apperrors.ErrConflict))
}

func TestDelete_OnlyMaster(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	repo := companymock.NewMockRepository(ctrl)
	uc := appcompany.NewUseCase(repo)

	id := uuid.New()

	t.Run("master can delete", func(t *testing.T) {
		repo.EXPECT().SoftDelete(gomock.Any(), id).Return(nil)
		err := uc.Delete(context.Background(), id, appcompany.Requester{Role: user.RoleMaster})
		require.NoError(t, err)
	})

	t.Run("admin cannot delete", func(t *testing.T) {
		err := uc.Delete(context.Background(), id, appcompany.Requester{Role: user.RoleAdmin})
		assert.True(t, errors.Is(err, apperrors.ErrForbidden))
	})
}
