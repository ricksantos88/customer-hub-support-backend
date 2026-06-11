package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	appuser "github.com/customer-hub/support-backend/internal/application/user"
	"github.com/customer-hub/support-backend/internal/domain/user"
	"github.com/customer-hub/support-backend/internal/interfaces/http/middleware"
	"github.com/customer-hub/support-backend/pkg/apperrors"
	"github.com/customer-hub/support-backend/pkg/httputil"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

type UserHandler struct {
	uc *appuser.UseCase
}

func NewUserHandler(uc *appuser.UseCase) *UserHandler {
	return &UserHandler{uc: uc}
}

func (h *UserHandler) requester(r *http.Request) appuser.Requester {
	return appuser.Requester{
		UserID:    middleware.GetUserID(r.Context()),
		CompanyID: middleware.GetCompanyID(r.Context()),
		Role:      user.Role(middleware.GetRole(r.Context())),
	}
}

func (h *UserHandler) handleErr(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, apperrors.ErrNotFound):
		httputil.Err(w, http.StatusNotFound, err.Error())
	case errors.Is(err, apperrors.ErrForbidden):
		httputil.Err(w, http.StatusForbidden, err.Error())
	case errors.Is(err, apperrors.ErrConflict):
		httputil.Err(w, http.StatusConflict, err.Error())
	case errors.Is(err, apperrors.ErrValidation):
		httputil.Err(w, http.StatusUnprocessableEntity, err.Error())
	default:
		httputil.Err(w, http.StatusInternalServerError, "internal server error")
	}
}

// ListUsers returns a paginated list of users based on the requester's role.
//
// @Route    GET /users
// @Summary  List Users
// @Tags     users
// @Query    page  "Page number (1-based)" optional
// @Query    limit "Results per page (max 100)" optional
// @Response 200 UserListResponse "OK"
// @Response 403 ErrorResponse   "Forbidden"
// @Auth     bearer
// @For      nethttp
func (h *UserHandler) ListUsers(w http.ResponseWriter, r *http.Request) {
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	if page <= 0 {
		page = 1
	}
	if limit <= 0 {
		limit = 20
	}
	if limit > 100 {
		httputil.Err(w, http.StatusUnprocessableEntity, "limit max is 100")
		return
	}

	filter := user.Filter{Page: page, Limit: limit}
	list, total, err := h.uc.List(r.Context(), filter, h.requester(r))
	if err != nil {
		h.handleErr(w, err)
		return
	}
	httputil.Paginated(w, list, page, limit, total)
}

// GetUser returns a single user by ID.
//
// @Route    GET /users/{id}
// @Summary  Get User
// @Tags     users
// @Path     id "User UUID"
// @Response 200 User          "OK"
// @Response 403 ErrorResponse "Forbidden"
// @Response 404 ErrorResponse "Not found"
// @Auth     bearer
// @For      nethttp
func (h *UserHandler) GetUser(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		httputil.Err(w, http.StatusUnprocessableEntity, "invalid user id")
		return
	}
	u, err := h.uc.Get(r.Context(), id, h.requester(r))
	if err != nil {
		h.handleErr(w, err)
		return
	}
	httputil.JSON(w, http.StatusOK, u)
}

// CreateUser creates a new user.
//
// @Route    POST /users
// @Summary  Create User
// @Tags     users
// @Body     "User data" required
// @Response 201 User          "Created"
// @Response 403 ErrorResponse "Forbidden"
// @Response 409 ErrorResponse "Conflict"
// @Response 422 ErrorResponse "Validation error"
// @Auth     bearer
// @For      nethttp
func (h *UserHandler) CreateUser(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Email        string     `json:"email"`
		Document     string     `json:"document"`
		Password     string     `json:"password"`
		Role         user.Role  `json:"role"`
		CompanyID    uuid.UUID  `json:"company_id"`
		ParentUserID *uuid.UUID `json:"parent_user_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httputil.Err(w, http.StatusUnprocessableEntity, "invalid request body")
		return
	}
	in := appuser.CreateInput{
		Email:        req.Email,
		Document:     req.Document,
		Password:     req.Password,
		Role:         req.Role,
		CompanyID:    req.CompanyID,
		ParentUserID: req.ParentUserID,
	}
	u, err := h.uc.Create(r.Context(), in, h.requester(r))
	if err != nil {
		h.handleErr(w, err)
		return
	}
	httputil.JSON(w, http.StatusCreated, u)
}

// UpdateUser replaces a user's mutable fields.
//
// @Route    PUT /users/{id}
// @Summary  Update User
// @Tags     users
// @Path     id "User UUID"
// @Body     "User data" required
// @Response 200 User          "Updated"
// @Response 403 ErrorResponse "Forbidden"
// @Response 404 ErrorResponse "Not found"
// @Auth     bearer
// @For      nethttp
func (h *UserHandler) UpdateUser(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		httputil.Err(w, http.StatusUnprocessableEntity, "invalid user id")
		return
	}
	var req struct {
		Email    string `json:"email"`
		Document string `json:"document"`
		Password string `json:"password"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httputil.Err(w, http.StatusUnprocessableEntity, "invalid request body")
		return
	}
	u, err := h.uc.Update(r.Context(), id, appuser.UpdateInput{
		Email:    req.Email,
		Document: req.Document,
		Password: req.Password,
	}, h.requester(r))
	if err != nil {
		h.handleErr(w, err)
		return
	}
	httputil.JSON(w, http.StatusOK, u)
}

// PartialUpdateUser partially updates a user's mutable fields.
//
// @Route    PATCH /users/{id}
// @Summary  Partial Update User
// @Tags     users
// @Path     id "User UUID"
// @Body     "Partial user data" optional
// @Response 200 User          "Updated"
// @Response 403 ErrorResponse "Forbidden"
// @Response 404 ErrorResponse "Not found"
// @Auth     bearer
// @For      nethttp
func (h *UserHandler) PartialUpdateUser(w http.ResponseWriter, r *http.Request) {
	h.UpdateUser(w, r)
}

// DeleteUser soft-deletes a user.
//
// @Route    DELETE /users/{id}
// @Summary  Delete User
// @Tags     users
// @Path     id "User UUID"
// @Response 200 -             "Deactivated"
// @Response 403 ErrorResponse "Forbidden"
// @Response 404 ErrorResponse "Not found"
// @Auth     bearer
// @For      nethttp
func (h *UserHandler) DeleteUser(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		httputil.Err(w, http.StatusUnprocessableEntity, "invalid user id")
		return
	}
	if err := h.uc.Delete(r.Context(), id, h.requester(r)); err != nil {
		h.handleErr(w, err)
		return
	}
	httputil.JSON(w, http.StatusOK, map[string]string{"message": "user deactivated"})
}
