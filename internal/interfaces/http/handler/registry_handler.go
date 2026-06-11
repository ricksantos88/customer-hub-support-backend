package handler

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/customer-hub/support-backend/internal/application/registry"
	"github.com/customer-hub/support-backend/internal/domain/company"
	"github.com/customer-hub/support-backend/pkg/apperrors"
	"github.com/customer-hub/support-backend/pkg/httputil"
)

type RegistryHandler struct {
	uc *registry.UseCase
}

func NewRegistryHandler(uc *registry.UseCase) *RegistryHandler {
	return &RegistryHandler{uc: uc}
}

type registryRequest struct {
	Company struct {
		CNPJ               string          `json:"cnpj"`
		RazaoSocial        string          `json:"razao_social"`
		NomeFantasia       string          `json:"nome_fantasia"`
		InscricaoEstadual  string          `json:"inscricao_estadual"`
		InscricaoMunicipal string          `json:"inscricao_municipal"`
		EmailContato       string          `json:"email_contato"`
		Telefone           string          `json:"telefone"`
		Address            company.Address `json:"endereco"`
	} `json:"company"`
	Admin struct {
		Email    string `json:"email"`
		Document string `json:"document"`
		Password string `json:"password"`
	} `json:"admin"`
}

// Register creates a new headquarters company and its admin user atomically.
//
// @Route    POST /registry
// @Summary  Register Company + Admin
// @Desc     Public endpoint. Creates a matriz company and an admin user in a single transaction.
// @Tags     registry
// @Body     registryRequest
// @Response 201 registryResponse "Created"
// @Response 409 ErrorResponse    "Conflict: cnpj or email already registered"
// @Response 422 ErrorResponse    "Validation error"
// @For      nethttp
func (h *RegistryHandler) Register(w http.ResponseWriter, r *http.Request) {
	var req registryRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httputil.Err(w, http.StatusUnprocessableEntity, "invalid request body")
		return
	}

	in := registry.Input{
		Company: registry.CompanyInput{
			CNPJ:               req.Company.CNPJ,
			RazaoSocial:        req.Company.RazaoSocial,
			NomeFantasia:       req.Company.NomeFantasia,
			InscricaoEstadual:  req.Company.InscricaoEstadual,
			InscricaoMunicipal: req.Company.InscricaoMunicipal,
			EmailContato:       req.Company.EmailContato,
			Telefone:           req.Company.Telefone,
			Address:            req.Company.Address,
		},
		Admin: registry.AdminInput{
			Email:    req.Admin.Email,
			Document: req.Admin.Document,
			Password: req.Admin.Password,
		},
	}

	out, err := h.uc.Register(r.Context(), in)
	if err != nil {
		switch {
		case errors.Is(err, apperrors.ErrConflict):
			httputil.Err(w, http.StatusConflict, err.Error())
		case errors.Is(err, apperrors.ErrValidation):
			httputil.Err(w, http.StatusUnprocessableEntity, err.Error())
		default:
			httputil.Err(w, http.StatusInternalServerError, "internal server error")
		}
		return
	}

	httputil.JSON(w, http.StatusCreated, map[string]any{
		"company": out.Company,
		"user":    out.User,
	})
}
