package user_test

import (
	"context"
	"errors"
	"testing"

	appuser "github.com/customer-hub/support-backend/internal/application/user"
	"github.com/customer-hub/support-backend/internal/domain/user"
	usermock "github.com/customer-hub/support-backend/internal/domain/user/mock"
	"github.com/customer-hub/support-backend/pkg/apperrors"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
)

func TestCreate_AdminCreatesManager(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	repo := usermock.NewMockRepository(ctrl)
	uc := appuser.NewUseCase(repo)

	companyID := uuid.New()
	req := appuser.Requester{Role: user.RoleAdmin, CompanyID: companyID}
	in := appuser.CreateInput{
		Email:     "mgr@test.com",
		Document:  "52998224725", // valid CPF
		Password:  "Manager@123",
		Role:      user.RoleManager,
		CompanyID: companyID,
	}

	repo.EXPECT().Create(gomock.Any(), gomock.Any()).Return(nil)

	u, err := uc.Create(context.Background(), in, req)
	require.NoError(t, err)
	assert.Equal(t, user.RoleManager, u.Role)
	assert.True(t, u.Active)
}

func TestCreate_AdminTriesAdmin_Forbidden(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	repo := usermock.NewMockRepository(ctrl)
	uc := appuser.NewUseCase(repo)

	req := appuser.Requester{Role: user.RoleAdmin}
	in := appuser.CreateInput{Role: user.RoleAdmin, Password: "Test@123", Document: "52998224725"}

	_, err := uc.Create(context.Background(), in, req)
	require.Error(t, err)
	assert.True(t, errors.Is(err, apperrors.ErrForbidden))
}

func TestCreate_ManagerCannotCreate(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	repo := usermock.NewMockRepository(ctrl)
	uc := appuser.NewUseCase(repo)

	req := appuser.Requester{Role: user.RoleManager}
	in := appuser.CreateInput{Role: user.RoleSingleUser, Password: "Test@123", Document: "52998224725"}

	_, err := uc.Create(context.Background(), in, req)
	require.Error(t, err)
	assert.True(t, errors.Is(err, apperrors.ErrForbidden))
}

func TestGet_SingleUserOnlyOwnProfile(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	repo := usermock.NewMockRepository(ctrl)
	uc := appuser.NewUseCase(repo)

	ownID := uuid.New()
	otherID := uuid.New()
	companyID := uuid.New()

	t.Run("own profile allowed", func(t *testing.T) {
		expected := &user.User{ID: ownID, CompanyID: companyID}
		repo.EXPECT().GetByID(gomock.Any(), ownID).Return(expected, nil)
		u, err := uc.Get(context.Background(), ownID, appuser.Requester{Role: user.RoleSingleUser, UserID: ownID})
		require.NoError(t, err)
		assert.Equal(t, ownID, u.ID)
	})

	t.Run("other profile forbidden", func(t *testing.T) {
		other := &user.User{ID: otherID, CompanyID: uuid.New()}
		repo.EXPECT().GetByID(gomock.Any(), otherID).Return(other, nil)
		_, err := uc.Get(context.Background(), otherID, appuser.Requester{Role: user.RoleSingleUser, UserID: ownID})
		assert.True(t, errors.Is(err, apperrors.ErrForbidden))
	})
}

func TestDelete_AdminOwnCompany(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	repo := usermock.NewMockRepository(ctrl)
	uc := appuser.NewUseCase(repo)

	companyID := uuid.New()
	userID := uuid.New()
	target := &user.User{ID: userID, CompanyID: companyID}

	t.Run("admin deletes from own company", func(t *testing.T) {
		repo.EXPECT().GetByID(gomock.Any(), userID).Return(target, nil)
		repo.EXPECT().SoftDelete(gomock.Any(), userID).Return(nil)
		err := uc.Delete(context.Background(), userID, appuser.Requester{Role: user.RoleAdmin, CompanyID: companyID})
		require.NoError(t, err)
	})

	t.Run("admin cannot delete from other company", func(t *testing.T) {
		repo.EXPECT().GetByID(gomock.Any(), userID).Return(target, nil)
		err := uc.Delete(context.Background(), userID, appuser.Requester{Role: user.RoleAdmin, CompanyID: uuid.New()})
		assert.True(t, errors.Is(err, apperrors.ErrForbidden))
	})
}
