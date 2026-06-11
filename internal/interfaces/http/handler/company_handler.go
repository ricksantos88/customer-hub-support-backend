package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	appcompany "github.com/customer-hub/support-backend/internal/application/company"
	"github.com/customer-hub/support-backend/internal/domain/company"
	"github.com/customer-hub/support-backend/internal/domain/user"
	"github.com/customer-hub/support-backend/internal/interfaces/http/middleware"
	"github.com/customer-hub/support-backend/pkg/apperrors"
	"github.com/customer-hub/support-backend/pkg/httputil"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

type CompanyHandler struct {
	uc *appcompany.UseCase
}

func NewCompanyHandler(uc *appcompany.UseCase) *CompanyHandler {
	return &CompanyHandler{uc: uc}
}

func (h *CompanyHandler) requester(r *http.Request) appcompany.Requester {
	return appcompany.Requester{
		UserID:    middleware.GetUserID(r.Context()),
		CompanyID: middleware.GetCompanyID(r.Context()),
		Role:      user.Role(middleware.GetRole(r.Context())),
	}
}

func (h *CompanyHandler) handleErr(w http.ResponseWriter, err error) {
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

// ListCompanies returns a paginated list of companies based on the requester's role.
//
// @Route    GET /companies
// @Summary  List Companies
// @Tags     companies
// @Query    page   "Page number (1-based)" optional
// @Query    limit  "Results per page (max 100)" optional
// @Query    active "Filter by active status" optional
// @Response 200 CompanyListResponse "OK"
// @Response 403 ErrorResponse      "Forbidden"
// @Auth     bearer
// @For      nethttp
func (h *CompanyHandler) ListCompanies(w http.ResponseWriter, r *http.Request) {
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

	filter := company.Filter{Page: page, Limit: limit}
	list, total, err := h.uc.List(r.Context(), filter, h.requester(r))
	if err != nil {
		h.handleErr(w, err)
		return
	}
	httputil.Paginated(w, list, page, limit, total)
}

// GetCompany returns a single company by ID.
//
// @Route    GET /companies/{id}
// @Summary  Get Company
// @Tags     companies
// @Path     id "Company UUID"
// @Response 200 Company       "OK"
// @Response 403 ErrorResponse "Forbidden"
// @Response 404 ErrorResponse "Not found"
// @Auth     bearer
// @For      nethttp
func (h *CompanyHandler) GetCompany(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		httputil.Err(w, http.StatusUnprocessableEntity, "invalid company id")
		return
	}
	c, err := h.uc.Get(r.Context(), id, h.requester(r))
	if err != nil {
		h.handleErr(w, err)
		return
	}
	httputil.JSON(w, http.StatusOK, c)
}

// CreateCompany creates a new company.
//
// @Route    POST /companies
// @Summary  Create Company
// @Tags     companies
// @Body     "Company data" required
// @Response 201 Company       "Created"
// @Response 403 ErrorResponse "Forbidden"
// @Response 409 ErrorResponse "Conflict"
// @Response 422 ErrorResponse "Validation error"
// @Auth     bearer
// @For      nethttp
func (h *CompanyHandler) CreateCompany(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Type               company.Type    `json:"type"`
		ParentCompanyID    *uuid.UUID      `json:"parent_company_id"`
		CNPJ               string          `json:"cnpj"`
		RazaoSocial        string          `json:"razao_social"`
		NomeFantasia       string          `json:"nome_fantasia"`
		InscricaoEstadual  string          `json:"inscricao_estadual"`
		InscricaoMunicipal string          `json:"inscricao_municipal"`
		EmailContato       string          `json:"email_contato"`
		Telefone           string          `json:"telefone"`
		Address            company.Address `json:"endereco"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httputil.Err(w, http.StatusUnprocessableEntity, "invalid request body")
		return
	}
	in := appcompany.CreateInput{
		Type:               req.Type,
		ParentCompanyID:    req.ParentCompanyID,
		CNPJ:               req.CNPJ,
		RazaoSocial:        req.RazaoSocial,
		NomeFantasia:       req.NomeFantasia,
		InscricaoEstadual:  req.InscricaoEstadual,
		InscricaoMunicipal: req.InscricaoMunicipal,
		EmailContato:       req.EmailContato,
		Telefone:           req.Telefone,
		Address:            req.Address,
	}
	c, err := h.uc.Create(r.Context(), in, h.requester(r))
	if err != nil {
		h.handleErr(w, err)
		return
	}
	httputil.JSON(w, http.StatusCreated, c)
}

// UpdateCompany replaces a company's mutable fields.
//
// @Route    PUT /companies/{id}
// @Summary  Update Company
// @Tags     companies
// @Path     id "Company UUID"
// @Body     "Company data" required
// @Response 200 Company       "Updated"
// @Response 403 ErrorResponse "Forbidden"
// @Response 404 ErrorResponse "Not found"
// @Auth     bearer
// @For      nethttp
func (h *CompanyHandler) UpdateCompany(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		httputil.Err(w, http.StatusUnprocessableEntity, "invalid company id")
		return
	}
	var req struct {
		RazaoSocial        string          `json:"razao_social"`
		NomeFantasia       string          `json:"nome_fantasia"`
		InscricaoEstadual  string          `json:"inscricao_estadual"`
		InscricaoMunicipal string          `json:"inscricao_municipal"`
		EmailContato       string          `json:"email_contato"`
		Telefone           string          `json:"telefone"`
		Address            company.Address `json:"endereco"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httputil.Err(w, http.StatusUnprocessableEntity, "invalid request body")
		return
	}
	in := appcompany.UpdateInput{
		RazaoSocial:        req.RazaoSocial,
		NomeFantasia:       req.NomeFantasia,
		InscricaoEstadual:  req.InscricaoEstadual,
		InscricaoMunicipal: req.InscricaoMunicipal,
		EmailContato:       req.EmailContato,
		Telefone:           req.Telefone,
		Address:            req.Address,
	}
	c, err := h.uc.Update(r.Context(), id, in, h.requester(r))
	if err != nil {
		h.handleErr(w, err)
		return
	}
	httputil.JSON(w, http.StatusOK, c)
}

// PartialUpdateCompany partially updates a company's mutable fields.
//
// @Route    PATCH /companies/{id}
// @Summary  Partial Update Company
// @Tags     companies
// @Path     id "Company UUID"
// @Body     "Partial company data" optional
// @Response 200 Company       "Updated"
// @Response 403 ErrorResponse "Forbidden"
// @Response 404 ErrorResponse "Not found"
// @Auth     bearer
// @For      nethttp
func (h *CompanyHandler) PartialUpdateCompany(w http.ResponseWriter, r *http.Request) {
	h.UpdateCompany(w, r)
}

// DeleteCompany soft-deletes a company (master only).
//
// @Route    DELETE /companies/{id}
// @Summary  Delete Company
// @Tags     companies
// @Path     id "Company UUID"
// @Response 200 -             "Deactivated"
// @Response 403 ErrorResponse "Forbidden — master only"
// @Response 404 ErrorResponse "Not found"
// @Auth     bearer
// @For      nethttp
func (h *CompanyHandler) DeleteCompany(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		httputil.Err(w, http.StatusUnprocessableEntity, "invalid company id")
		return
	}
	if err := h.uc.Delete(r.Context(), id, h.requester(r)); err != nil {
		h.handleErr(w, err)
		return
	}
	httputil.JSON(w, http.StatusOK, map[string]string{"message": "company deactivated"})
}
