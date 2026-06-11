package auth_test

import (
	"context"
	"errors"
	"testing"
	"time"

	appauth "github.com/customer-hub/support-backend/internal/application/auth"
	domainAuth "github.com/customer-hub/support-backend/internal/domain/auth"
	authmock "github.com/customer-hub/support-backend/internal/domain/auth/mock"
	"github.com/customer-hub/support-backend/internal/domain/user"
	usermock "github.com/customer-hub/support-backend/internal/domain/user/mock"
	"github.com/customer-hub/support-backend/pkg/apperrors"
	"github.com/customer-hub/support-backend/pkg/crypto"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
)

func TestLogin_Success(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	userRepo := usermock.NewMockRepository(ctrl)
	authRepo := authmock.NewMockRepository(ctrl)
	uc := appauth.NewUseCase(userRepo, authRepo)

	hash, _ := crypto.HashPassword("Admin@123")
	u := &user.User{
		ID:           uuid.New(),
		Email:        "admin@test.com",
		PasswordHash: hash,
		Role:         user.RoleAdmin,
		CompanyID:    uuid.New(),
		Active:       true,
	}

	userRepo.EXPECT().GetByEmail(gomock.Any(), "admin@test.com").Return(u, nil)
	authRepo.EXPECT().Save(gomock.Any(), gomock.Any()).Return(nil)

	pair, err := uc.Login(context.Background(), "admin@test.com", "Admin@123")
	require.NoError(t, err)
	assert.NotEmpty(t, pair.AccessToken)
	assert.NotEmpty(t, pair.RefreshToken)
}

func TestLogin_WrongPassword(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	userRepo := usermock.NewMockRepository(ctrl)
	authRepo := authmock.NewMockRepository(ctrl)
	uc := appauth.NewUseCase(userRepo, authRepo)

	hash, _ := crypto.HashPassword("correct")
	u := &user.User{ID: uuid.New(), PasswordHash: hash, Active: true}
	userRepo.EXPECT().GetByEmail(gomock.Any(), "x@x.com").Return(u, nil)

	_, err := uc.Login(context.Background(), "x@x.com", "wrong")
	require.Error(t, err)
	assert.True(t, errors.Is(err, apperrors.ErrInvalidCredentials))
}

func TestLogin_AccountDisabled(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	userRepo := usermock.NewMockRepository(ctrl)
	authRepo := authmock.NewMockRepository(ctrl)
	uc := appauth.NewUseCase(userRepo, authRepo)

	hash, _ := crypto.HashPassword("pass")
	u := &user.User{ID: uuid.New(), PasswordHash: hash, Active: false}
	userRepo.EXPECT().GetByEmail(gomock.Any(), "x@x.com").Return(u, nil)

	_, err := uc.Login(context.Background(), "x@x.com", "pass")
	assert.True(t, errors.Is(err, apperrors.ErrAccountDisabled))
}

func TestRefresh_Success(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	userRepo := usermock.NewMockRepository(ctrl)
	authRepo := authmock.NewMockRepository(ctrl)
	uc := appauth.NewUseCase(userRepo, authRepo)

	uid := uuid.New()
	rt := &domainAuth.RefreshToken{
		Token:     "valid-token",
		UserID:    uid,
		ExpiresAt: time.Now().Add(time.Hour),
	}
	u := &user.User{ID: uid, CompanyID: uuid.New(), Role: user.RoleAdmin, Active: true}

	authRepo.EXPECT().GetByToken(gomock.Any(), "valid-token").Return(rt, nil)
	authRepo.EXPECT().RevokeToken(gomock.Any(), "valid-token").Return(nil)
	userRepo.EXPECT().GetByID(gomock.Any(), uid).Return(u, nil)
	authRepo.EXPECT().Save(gomock.Any(), gomock.Any()).Return(nil)

	pair, err := uc.Refresh(context.Background(), "valid-token")
	require.NoError(t, err)
	assert.NotEmpty(t, pair.AccessToken)
}

func TestRefresh_ExpiredToken(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	userRepo := usermock.NewMockRepository(ctrl)
	authRepo := authmock.NewMockRepository(ctrl)
	uc := appauth.NewUseCase(userRepo, authRepo)

	rt := &domainAuth.RefreshToken{
		Token:     "expired",
		UserID:    uuid.New(),
		ExpiresAt: time.Now().Add(-time.Hour),
	}
	authRepo.EXPECT().GetByToken(gomock.Any(), "expired").Return(rt, nil)

	_, err := uc.Refresh(context.Background(), "expired")
	assert.True(t, errors.Is(err, apperrors.ErrTokenExpired))
}

func TestRefresh_RevokedToken(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	userRepo := usermock.NewMockRepository(ctrl)
	authRepo := authmock.NewMockRepository(ctrl)
	uc := appauth.NewUseCase(userRepo, authRepo)

	revokedAt := time.Now().Add(-time.Minute)
	rt := &domainAuth.RefreshToken{
		Token:     "revoked",
		UserID:    uuid.New(),
		ExpiresAt: time.Now().Add(time.Hour),
		RevokedAt: &revokedAt,
	}
	authRepo.EXPECT().GetByToken(gomock.Any(), "revoked").Return(rt, nil)

	_, err := uc.Refresh(context.Background(), "revoked")
	assert.True(t, errors.Is(err, apperrors.ErrTokenRevoked))
}
