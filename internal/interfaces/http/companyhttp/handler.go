package companyhttp

import (
	"net/http"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"
	appcompany "github.com/gwtech/customer-hub-support-backend/internal/application/company"
	domcompany "github.com/gwtech/customer-hub-support-backend/internal/domain/company"
	"github.com/gwtech/customer-hub-support-backend/internal/interfaces/http/authctx"
	"github.com/gwtech/customer-hub-support-backend/pkg/apperrors"
	"github.com/gwtech/customer-hub-support-backend/pkg/httputil"
)

const maxBody = 1 << 20

// Handler exposes the company/branch endpoints. All routes require auth, so the
// auth middleware is applied by the caller when mounting.
type Handler struct {
	svc *appcompany.Service
}

func NewHandler(svc *appcompany.Service) *Handler { return &Handler{svc: svc} }

// Routes registers the company/branch routes (mounted behind the auth middleware).
func (h *Handler) Routes(r chi.Router) {
	r.Route("/companies", func(cr chi.Router) {
		cr.Post("/", h.CreateCompany)
		cr.Get("/", h.ListCompanies)
		cr.Get("/{id}", h.GetCompany)
		cr.Put("/{id}", h.UpdateCompany)
		cr.Delete("/{id}", h.DeleteCompany)
		cr.Get("/{id}/users", h.ListCompanyUsers)
		cr.Post("/{id}/users", h.LinkUsers)
		cr.Delete("/{id}/users/{user_id}", h.UnlinkUser)
	})
	r.Route("/branches", func(br chi.Router) {
		br.Post("/", h.CreateBranch)
		br.Get("/", h.ListBranches)
	})
	r.Get("/clients/{client_id}/companies", h.ListClientCompanies)
}

// CreateCompany cadastra uma empresa matriz e vincula o criador.
//
// @Route    POST /v1/companies
// @Summary  Criar empresa
// @Tags     companies
// @Body     "Dados cadastrais/fiscais da empresa" required
// @Response 201 CompanyResponse "Empresa criada"
// @Response 401 ErrorResponse   "Não autenticado"
// @Response 403 ErrorResponse   "Sem permissão"
// @Response 409 ErrorResponse   "CNPJ duplicado"
// @Response 422 ErrorResponse   "Validação"
// @Auth     bearer
func (h *Handler) CreateCompany(w http.ResponseWriter, r *http.Request) {
	caller := authctx.From(r.Context())
	var req CompanyRequest
	if err := httputil.DecodeJSON(r, &req, maxBody); err != nil {
		httputil.Error(w, r, err)
		return
	}
	in, err := toInput(req)
	if err != nil {
		httputil.Error(w, r, err)
		return
	}
	c, err := h.svc.CreateCompany(r.Context(), caller, in)
	if err != nil {
		httputil.Error(w, r, err)
		return
	}
	httputil.JSON(w, http.StatusCreated, toCompanyResponse(c))
}

// ListCompanies lista empresas (escopo por vínculo para manager).
//
// @Route    GET /v1/companies
// @Summary  Listar empresas
// @Tags     companies
// @Query    limit "Itens por página" optional
// @Query    offset "Deslocamento" optional
// @Query    active "Filtro por status" optional
// @Query    city "Filtro por cidade" optional
// @Query    tax_regime "Filtro por regime" optional
// @Query    registration_status "Filtro por situação" optional
// @Query    sort "Ordenação (campo:asc|desc)" optional
// @Response 200 PaginatedCompanies "Lista paginada"
// @Response 401 ErrorResponse "Não autenticado"
// @Response 403 ErrorResponse "Sem permissão"
// @Auth     bearer
func (h *Handler) ListCompanies(w http.ResponseWriter, r *http.Request) {
	caller := authctx.From(r.Context())
	page, err := h.svc.ListCompanies(r.Context(), caller, companyFilter(r))
	if err != nil {
		httputil.Error(w, r, err)
		return
	}
	resp := PaginatedCompanies{
		Data:       make([]CompanyResponse, 0, len(page.Data)),
		Pagination: Pagination{Limit: page.Limit, Offset: page.Offset, Total: page.Total},
	}
	for i := range page.Data {
		resp.Data = append(resp.Data, toCompanyResponse(&page.Data[i]))
	}
	httputil.JSON(w, http.StatusOK, resp)
}

// GetCompany retorna o detalhe de uma empresa.
//
// @Route    GET /v1/companies/{id}
// @Summary  Detalhe de empresa
// @Tags     companies
// @Path     id "ID da empresa"
// @Response 200 CompanyResponse "Empresa"
// @Response 401 ErrorResponse "Não autenticado"
// @Response 404 ErrorResponse "Inexistente ou sem permissão"
// @Auth     bearer
func (h *Handler) GetCompany(w http.ResponseWriter, r *http.Request) {
	caller := authctx.From(r.Context())
	c, err := h.svc.GetCompany(r.Context(), caller, chi.URLParam(r, "id"))
	if err != nil {
		httputil.Error(w, r, err)
		return
	}
	httputil.JSON(w, http.StatusOK, toCompanyResponse(c))
}

// UpdateCompany atualiza os dados de uma empresa.
//
// @Route    PUT /v1/companies/{id}
// @Summary  Atualizar empresa
// @Tags     companies
// @Path     id "ID da empresa"
// @Body     "Dados atualizáveis" required
// @Response 200 CompanyResponse "Empresa atualizada"
// @Response 401 ErrorResponse "Não autenticado"
// @Response 403 ErrorResponse "Sem permissão"
// @Response 404 ErrorResponse "Inexistente ou sem permissão"
// @Response 409 ErrorResponse "CNPJ duplicado"
// @Response 422 ErrorResponse "Validação"
// @Auth     bearer
func (h *Handler) UpdateCompany(w http.ResponseWriter, r *http.Request) {
	caller := authctx.From(r.Context())
	var req CompanyRequest
	if err := httputil.DecodeJSON(r, &req, maxBody); err != nil {
		httputil.Error(w, r, err)
		return
	}
	in, err := toInput(req)
	if err != nil {
		httputil.Error(w, r, err)
		return
	}
	c, err := h.svc.UpdateCompany(r.Context(), caller, chi.URLParam(r, "id"), in)
	if err != nil {
		httputil.Error(w, r, err)
		return
	}
	httputil.JSON(w, http.StatusOK, toCompanyResponse(c))
}

// DeleteCompany desativa a empresa e suas filiais em cascata.
//
// @Route    DELETE /v1/companies/{id}
// @Summary  Remover empresa (soft delete + cascata)
// @Tags     companies
// @Path     id "ID da empresa"
// @Response 204 EmptyResponse "Removida"
// @Response 401 ErrorResponse "Não autenticado"
// @Response 403 ErrorResponse "Sem permissão"
// @Response 404 ErrorResponse "Inexistente ou sem permissão"
// @Auth     bearer
func (h *Handler) DeleteCompany(w http.ResponseWriter, r *http.Request) {
	caller := authctx.From(r.Context())
	if err := h.svc.DeleteCompany(r.Context(), caller, chi.URLParam(r, "id")); err != nil {
		httputil.Error(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// CreateBranch cria uma filial sob uma matriz ativa.
//
// @Route    POST /v1/branches
// @Summary  Criar filial
// @Tags     branches
// @Body     "Dados da filial + company_id" required
// @Response 201 BranchResponse "Filial criada"
// @Response 401 ErrorResponse "Não autenticado"
// @Response 403 ErrorResponse "Sem permissão"
// @Response 404 ErrorResponse "Matriz inexistente/sem acesso"
// @Response 409 ErrorResponse "CNPJ duplicado"
// @Response 422 ErrorResponse "Validação"
// @Auth     bearer
func (h *Handler) CreateBranch(w http.ResponseWriter, r *http.Request) {
	caller := authctx.From(r.Context())
	var req BranchRequest
	if err := httputil.DecodeJSON(r, &req, maxBody); err != nil {
		httputil.Error(w, r, err)
		return
	}
	in, err := toInput(req.CompanyRequest)
	if err != nil {
		httputil.Error(w, r, err)
		return
	}
	in.CompanyID = req.CompanyID
	b, err := h.svc.CreateBranch(r.Context(), caller, in)
	if err != nil {
		httputil.Error(w, r, err)
		return
	}
	httputil.JSON(w, http.StatusCreated, toBranchResponse(b))
}

// ListBranches lista filiais (filtro company_id; escopo p/ manager).
//
// @Route    GET /v1/branches
// @Summary  Listar filiais
// @Tags     branches
// @Query    company_id "Filtro pela matriz" optional
// @Query    limit "Itens por página" optional
// @Query    offset "Deslocamento" optional
// @Response 200 PaginatedBranches "Lista paginada"
// @Response 401 ErrorResponse "Não autenticado"
// @Response 403 ErrorResponse "Sem permissão"
// @Auth     bearer
func (h *Handler) ListBranches(w http.ResponseWriter, r *http.Request) {
	caller := authctx.From(r.Context())
	f := companyFilter(r)
	f.CompanyID = r.URL.Query().Get("company_id")
	page, err := h.svc.ListBranches(r.Context(), caller, f)
	if err != nil {
		httputil.Error(w, r, err)
		return
	}
	resp := PaginatedBranches{
		Data:       make([]BranchResponse, 0, len(page.Data)),
		Pagination: Pagination{Limit: page.Limit, Offset: page.Offset, Total: page.Total},
	}
	for i := range page.Data {
		resp.Data = append(resp.Data, toBranchResponse(&page.Data[i]))
	}
	httputil.JSON(w, http.StatusOK, resp)
}

// ListCompanyUsers lista os usuários vinculados a uma empresa.
//
// @Route    GET /v1/companies/{id}/users
// @Summary  Listar vínculos de usuários
// @Tags     companies
// @Path     id "ID da empresa"
// @Response 200 LinkResponse "Vínculos"
// @Response 401 ErrorResponse "Não autenticado"
// @Response 404 ErrorResponse "Sem permissão"
// @Auth     bearer
func (h *Handler) ListCompanyUsers(w http.ResponseWriter, r *http.Request) {
	caller := authctx.From(r.Context())
	links, err := h.svc.ListCompanyUsers(r.Context(), caller, chi.URLParam(r, "id"))
	if err != nil {
		httputil.Error(w, r, err)
		return
	}
	out := make([]LinkResponse, 0, len(links))
	for _, l := range links {
		out = append(out, toLinkResponse(l))
	}
	httputil.JSON(w, http.StatusOK, out)
}

// LinkUsers vincula usuários (master/admin/manager) a uma empresa.
//
// @Route    POST /v1/companies/{id}/users
// @Summary  Vincular usuários
// @Tags     companies
// @Path     id "ID da empresa"
// @Body     "Lista de user_ids" required
// @Response 201 LinkResponse "Vínculos criados"
// @Response 403 ErrorResponse "Sem permissão"
// @Response 404 ErrorResponse "Empresa inexistente/sem acesso"
// @Response 409 ErrorResponse "Vínculo já existe"
// @Response 422 ErrorResponse "Usuário inválido (ex.: client)"
// @Auth     bearer
func (h *Handler) LinkUsers(w http.ResponseWriter, r *http.Request) {
	caller := authctx.From(r.Context())
	var req LinkUsersRequest
	if err := httputil.DecodeJSON(r, &req, maxBody); err != nil {
		httputil.Error(w, r, err)
		return
	}
	links, err := h.svc.LinkUsers(r.Context(), caller, chi.URLParam(r, "id"), req.UserIDs)
	if err != nil {
		httputil.Error(w, r, err)
		return
	}
	out := make([]LinkResponse, 0, len(links))
	for _, l := range links {
		out = append(out, toLinkResponse(l))
	}
	httputil.JSON(w, http.StatusCreated, out)
}

// UnlinkUser remove o vínculo de um usuário com a empresa.
//
// @Route    DELETE /v1/companies/{id}/users/{user_id}
// @Summary  Desvincular usuário
// @Tags     companies
// @Path     id "ID da empresa"
// @Path     user_id "ID do usuário"
// @Response 204 EmptyResponse "Vínculo removido"
// @Response 403 ErrorResponse "Sem permissão"
// @Response 404 ErrorResponse "Vínculo inexistente"
// @Auth     bearer
func (h *Handler) UnlinkUser(w http.ResponseWriter, r *http.Request) {
	caller := authctx.From(r.Context())
	if err := h.svc.UnlinkUser(r.Context(), caller, chi.URLParam(r, "id"), chi.URLParam(r, "user_id")); err != nil {
		httputil.Error(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// ListClientCompanies lista as empresas vinculadas a um cliente.
//
// @Route    GET /v1/clients/{client_id}/companies
// @Summary  Empresas de um cliente
// @Tags     clients
// @Path     client_id "ID do cliente"
// @Response 200 PaginatedCompanies "Lista de empresas do cliente"
// @Response 401 ErrorResponse "Não autenticado"
// @Response 404 ErrorResponse "Sem permissão"
// @Auth     bearer
func (h *Handler) ListClientCompanies(w http.ResponseWriter, r *http.Request) {
	caller := authctx.From(r.Context())
	page, err := h.svc.ListClientCompanies(r.Context(), caller, chi.URLParam(r, "client_id"))
	if err != nil {
		httputil.Error(w, r, err)
		return
	}
	resp := PaginatedCompanies{
		Data:       make([]CompanyResponse, 0, len(page.Data)),
		Pagination: Pagination{Limit: page.Limit, Offset: page.Offset, Total: page.Total},
	}
	for i := range page.Data {
		resp.Data = append(resp.Data, toCompanyResponse(&page.Data[i]))
	}
	httputil.JSON(w, http.StatusOK, resp)
}

// --- helpers ---

func toInput(req CompanyRequest) (appcompany.Input, error) {
	in := appcompany.Input{
		LegalName: req.LegalName, TradeName: req.TradeName, CNPJ: req.CNPJ,
		StateRegistration: req.StateRegistration, MunicipalRegistration: req.MunicipalRegistration,
		NIRE: req.NIRE, TaxRegime: req.TaxRegime, LegalNature: req.LegalNature,
		CompanySize: req.CompanySize, PrimaryCNAE: req.PrimaryCNAE, SecondaryCNAEs: req.SecondaryCNAEs,
		ShareCapital: req.ShareCapital, RegistrationStatus: req.RegistrationStatus,
		Phone: req.Phone, Email: req.Email, Address: req.Address,
	}
	if req.FoundationDate != nil && *req.FoundationDate != "" {
		t, err := time.Parse("2006-01-02", *req.FoundationDate)
		if err != nil {
			return in, apperrors.Validation("foundation_date deve estar no formato YYYY-MM-DD")
		}
		in.FoundationDate = &t
	}
	return in, nil
}

func companyFilter(r *http.Request) domcompany.ListFilter {
	f := domcompany.ListFilter{
		Limit:              clampLimit(queryInt(r, "limit", 20)),
		Offset:             max0(queryInt(r, "offset", 0)),
		City:               r.URL.Query().Get("city"),
		TaxRegime:          r.URL.Query().Get("tax_regime"),
		RegistrationStatus: r.URL.Query().Get("registration_status"),
		Sort:               r.URL.Query().Get("sort"),
	}
	if v := r.URL.Query().Get("active"); v != "" {
		if b, err := strconv.ParseBool(v); err == nil {
			f.Active = &b
		}
	}
	return f
}

func queryInt(r *http.Request, key string, def int) int {
	if v := r.URL.Query().Get(key); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			return n
		}
	}
	return def
}

func clampLimit(n int) int {
	if n < 1 {
		return 1
	}
	if n > 100 {
		return 100
	}
	return n
}

func max0(n int) int {
	if n < 0 {
		return 0
	}
	return n
}
