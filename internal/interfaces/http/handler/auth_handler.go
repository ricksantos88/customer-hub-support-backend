package handler

import (
	"encoding/json"
	"errors"
	"net/http"

	appauth "github.com/customer-hub/support-backend/internal/application/auth"
	"github.com/customer-hub/support-backend/internal/interfaces/http/middleware"
	"github.com/customer-hub/support-backend/pkg/apperrors"
	"github.com/customer-hub/support-backend/pkg/httputil"
)

type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type RefreshRequest struct {
	RefreshToken string `json:"refresh_token"`
}

type AuthHandler struct {
	uc *appauth.UseCase
}

func NewAuthHandler(uc *appauth.UseCase) *AuthHandler {
	return &AuthHandler{uc: uc}
}

// Login authenticates a user and returns a JWT token pair.
//
// @Route    POST /auth/login
// @Summary  User Login
// @Desc     Validates credentials and returns access_token (15min) + refresh_token (7d).
// @Tags     auth
// @Body     "Login credentials" required
// @Response 200 TokenPair        "Authenticated"
// @Response 401 ErrorResponse     "Invalid credentials"
// @Response 403 ErrorResponse     "Account disabled"
// @Response 422 ErrorResponse     "Validation error"
// @For      nethttp
func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var req LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Email == "" || req.Password == "" {
		httputil.Err(w, http.StatusUnprocessableEntity, "email and password are required")
		return
	}

	pair, err := h.uc.Login(r.Context(), req.Email, req.Password)
	if err != nil {
		switch {
		case errors.Is(err, apperrors.ErrAccountDisabled):
			httputil.Err(w, http.StatusForbidden, err.Error())
		case errors.Is(err, apperrors.ErrInvalidCredentials):
			httputil.Err(w, http.StatusUnauthorized, err.Error())
		default:
			httputil.Err(w, http.StatusInternalServerError, "internal server error")
		}
		return
	}
	httputil.JSON(w, http.StatusOK, pair)
}

// Refresh renews an access token using a valid refresh token (rotation).
//
// @Route    POST /auth/refresh
// @Summary  Refresh Token
// @Desc     Validates refresh_token, revokes it, and issues a new token pair.
// @Tags     auth
// @Body     "Refresh token" required
// @Response 200 TokenPair     "New token pair"
// @Response 401 ErrorResponse     "Token expired or revoked"
// @For      nethttp
func (h *AuthHandler) Refresh(w http.ResponseWriter, r *http.Request) {
	var req RefreshRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.RefreshToken == "" {
		httputil.Err(w, http.StatusUnprocessableEntity, "refresh_token is required")
		return
	}

	pair, err := h.uc.Refresh(r.Context(), req.RefreshToken)
	if err != nil {
		switch {
		case errors.Is(err, apperrors.ErrTokenExpired):
			httputil.Err(w, http.StatusUnauthorized, err.Error())
		case errors.Is(err, apperrors.ErrTokenRevoked), errors.Is(err, apperrors.ErrInvalidToken):
			httputil.Err(w, http.StatusUnauthorized, err.Error())
		default:
			httputil.Err(w, http.StatusInternalServerError, "internal server error")
		}
		return
	}
	httputil.JSON(w, http.StatusOK, pair)
}

// Logout revokes the user's active refresh token.
//
// @Route    POST /auth/logout
// @Summary  Logout
// @Desc     Revokes the refresh token for the authenticated user.
// @Tags     auth
// @Response 204 ""           "Logged out"
// @Response 401 ErrorResponse "Unauthorized"
// @Auth     bearer
// @For      nethttp
func (h *AuthHandler) Logout(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r.Context())
	if err := h.uc.Logout(r.Context(), userID); err != nil {
		httputil.Err(w, http.StatusInternalServerError, "internal server error")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
