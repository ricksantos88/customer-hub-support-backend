package userhttp

import (
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/gwtech/customer-hub-support-backend/internal/application/identity"
	domuser "github.com/gwtech/customer-hub-support-backend/internal/domain/user"
	"github.com/gwtech/customer-hub-support-backend/internal/interfaces/http/authctx"
	"github.com/gwtech/customer-hub-support-backend/internal/interfaces/http/ratelimit"
	"github.com/gwtech/customer-hub-support-backend/pkg/httputil"
)

const maxBody = 1 << 20 // 1 MiB

// Handler exposes the identity endpoints.
type Handler struct {
	svc   *identity.Service
	parse ParseFunc
	rl    *ratelimit.Limiter
}

// NewHandler builds the identity HTTP handler.
func NewHandler(svc *identity.Service, parse ParseFunc, rl *ratelimit.Limiter) *Handler {
	return &Handler{svc: svc, parse: parse, rl: rl}
}

// Routes registers the identity routes on the given /v1 router.
func (h *Handler) Routes(r chi.Router) {
	// Public endpoints (rate limited).
	r.Group(func(pub chi.Router) {
		pub.Use(h.rl.Middleware)
		pub.Post("/register", h.Register)
		pub.Post("/auth/login", h.Login)
		pub.Post("/auth/refresh", h.Refresh)
	})

	// Authenticated endpoints.
	r.Group(func(priv chi.Router) {
		priv.Use(Authenticator(h.parse))
		priv.Route("/users", func(ur chi.Router) {
			ur.Post("/", h.Create)
			ur.Get("/", h.List)
			ur.Get("/{id}", h.Get)
			ur.Put("/{id}", h.Update)
			ur.Delete("/{id}", h.Delete)
			ur.Post("/{id}/change-password", h.ChangePassword)
		})
	})
}

// Register creates a public manager account.
//
// @Route    POST /v1/register
// @Summary  Registro público de manager
// @Tags     auth
// @Body     "Dados do novo manager" required
// @Response 201 UserResponse  "Usuário criado"
// @Response 409 ErrorResponse "Email/documento já cadastrado"
// @Response 422 ErrorResponse "Validação"
// @Response 429 ErrorResponse "Rate limit"
func (h *Handler) Register(w http.ResponseWriter, r *http.Request) {
	var req RegisterRequest
	if err := httputil.DecodeJSON(r, &req, maxBody); err != nil {
		httputil.Error(w, r, err)
		return
	}
	u, err := h.svc.Register(r.Context(), identity.RegisterInput{
		Name: req.Name, Email: req.Email, Document: req.Document, Password: req.Password,
	})
	if err != nil {
		httputil.Error(w, r, err)
		return
	}
	httputil.JSON(w, http.StatusCreated, toUserResponse(u))
}

// Login authenticates and issues a token pair.
//
// @Route    POST /v1/auth/login
// @Summary  Autenticação (login)
// @Tags     auth
// @Body     "Credenciais" required
// @Response 200 TokenResponse "Par de tokens"
// @Response 401 ErrorResponse "Credenciais inválidas"
// @Response 429 ErrorResponse "Rate limit"
func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {
	var req LoginRequest
	if err := httputil.DecodeJSON(r, &req, maxBody); err != nil {
		httputil.Error(w, r, err)
		return
	}
	pair, err := h.svc.Login(r.Context(), req.Email, req.Password)
	if err != nil {
		httputil.Error(w, r, err)
		return
	}
	httputil.JSON(w, http.StatusOK, toTokenResponse(pair))
}

// Refresh rotates the refresh token and issues a new pair.
//
// @Route    POST /v1/auth/refresh
// @Summary  Renovação de tokens
// @Tags     auth
// @Body     "Refresh token" required
// @Response 200 TokenResponse "Novo par de tokens"
// @Response 401 ErrorResponse "Refresh inválido/expirado/revogado"
// @Response 429 ErrorResponse "Rate limit"
func (h *Handler) Refresh(w http.ResponseWriter, r *http.Request) {
	var req RefreshRequest
	if err := httputil.DecodeJSON(r, &req, maxBody); err != nil {
		httputil.Error(w, r, err)
		return
	}
	if req.RefreshToken == "" {
		if c, err := r.Cookie("refresh_token"); err == nil {
			req.RefreshToken = c.Value
		}
	}
	pair, err := h.svc.Refresh(r.Context(), req.RefreshToken)
	if err != nil {
		httputil.Error(w, r, err)
		return
	}
	httputil.JSON(w, http.StatusOK, toTokenResponse(pair))
}

// Create creates a user under the RBAC hierarchy.
//
// @Route    POST /v1/users
// @Summary  Criar usuário (autenticado)
// @Tags     users
// @Body     "Dados do usuário + role" required
// @Response 201 UserResponse  "Usuário criado"
// @Response 401 ErrorResponse "Não autenticado"
// @Response 403 ErrorResponse "Role acima do permitido"
// @Response 409 ErrorResponse "Email/documento já cadastrado"
// @Response 422 ErrorResponse "Validação"
// @Auth     bearer
func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	caller := authctx.From(r.Context())
	var req CreateUserRequest
	if err := httputil.DecodeJSON(r, &req, maxBody); err != nil {
		httputil.Error(w, r, err)
		return
	}
	u, err := h.svc.Create(r.Context(), caller, identity.CreateInput{
		RegisterInput: identity.RegisterInput{Name: req.Name, Email: req.Email, Document: req.Document, Password: req.Password},
		Role:          domuser.Role(req.Role),
	})
	if err != nil {
		httputil.Error(w, r, err)
		return
	}
	httputil.JSON(w, http.StatusCreated, toUserResponse(u))
}

// List returns users honoring the caller's scope.
//
// @Route    GET /v1/users
// @Summary  Listar usuários
// @Tags     users
// @Query    limit "Itens por página (1-100)" optional
// @Query    offset "Deslocamento" optional
// @Query    role "Filtro por role" optional
// @Query    active "Filtro por status" optional
// @Response 200 PaginatedUsers "Lista paginada"
// @Response 401 ErrorResponse  "Não autenticado"
// @Response 403 ErrorResponse  "Sem permissão (client)"
// @Auth     bearer
func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	caller := authctx.From(r.Context())
	filter := domuser.ListFilter{
		Limit:  clampLimit(queryInt(r, "limit", 20)),
		Offset: max0(queryInt(r, "offset", 0)),
	}
	if v := r.URL.Query().Get("role"); v != "" {
		role := domuser.Role(v)
		filter.Role = &role
	}
	if v := r.URL.Query().Get("active"); v != "" {
		if b, err := strconv.ParseBool(v); err == nil {
			filter.Active = &b
		}
	}
	page, err := h.svc.List(r.Context(), caller, filter)
	if err != nil {
		httputil.Error(w, r, err)
		return
	}
	resp := PaginatedUsers{
		Data:       make([]UserResponse, 0, len(page.Data)),
		Pagination: Pagination{Limit: page.Limit, Offset: page.Offset, Total: page.Total},
	}
	for i := range page.Data {
		resp.Data = append(resp.Data, toUserResponse(&page.Data[i]))
	}
	httputil.JSON(w, http.StatusOK, resp)
}

// Get returns a single user (uniform 404 when missing or out of scope).
//
// @Route    GET /v1/users/{id}
// @Summary  Detalhe de usuário
// @Tags     users
// @Path     id "ID do usuário"
// @Response 200 UserResponse  "Usuário"
// @Response 401 ErrorResponse "Não autenticado"
// @Response 404 ErrorResponse "Inexistente ou sem permissão"
// @Auth     bearer
func (h *Handler) Get(w http.ResponseWriter, r *http.Request) {
	caller := authctx.From(r.Context())
	u, err := h.svc.Get(r.Context(), caller, chi.URLParam(r, "id"))
	if err != nil {
		httputil.Error(w, r, err)
		return
	}
	httputil.JSON(w, http.StatusOK, toUserResponse(u))
}

// Update mutates a user (role limited by RN01/RN08).
//
// @Route    PUT /v1/users/{id}
// @Summary  Atualizar usuário
// @Tags     users
// @Path     id "ID do usuário"
// @Body     "Campos atualizáveis" required
// @Response 200 UserResponse  "Usuário atualizado"
// @Response 401 ErrorResponse "Não autenticado"
// @Response 403 ErrorResponse "Sem permissão"
// @Response 404 ErrorResponse "Inexistente ou sem permissão"
// @Response 409 ErrorResponse "Email/documento já cadastrado"
// @Response 422 ErrorResponse "Validação"
// @Auth     bearer
func (h *Handler) Update(w http.ResponseWriter, r *http.Request) {
	caller := authctx.From(r.Context())
	var req UpdateUserRequest
	if err := httputil.DecodeJSON(r, &req, maxBody); err != nil {
		httputil.Error(w, r, err)
		return
	}
	in := identity.UpdateInput{Name: req.Name, Email: req.Email, Document: req.Document}
	if req.Role != nil {
		role := domuser.Role(*req.Role)
		in.Role = &role
	}
	u, err := h.svc.Update(r.Context(), caller, chi.URLParam(r, "id"), in)
	if err != nil {
		httputil.Error(w, r, err)
		return
	}
	httputil.JSON(w, http.StatusOK, toUserResponse(u))
}

// Delete soft-deletes a user.
//
// @Route    DELETE /v1/users/{id}
// @Summary  Remover usuário (soft delete)
// @Tags     users
// @Path     id "ID do usuário"
// @Response 204 EmptyResponse "Removido"
// @Response 401 ErrorResponse "Não autenticado"
// @Response 403 ErrorResponse "Sem permissão"
// @Response 404 ErrorResponse "Inexistente ou sem permissão"
// @Auth     bearer
func (h *Handler) Delete(w http.ResponseWriter, r *http.Request) {
	caller := authctx.From(r.Context())
	if err := h.svc.Delete(r.Context(), caller, chi.URLParam(r, "id")); err != nil {
		httputil.Error(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// ChangePassword changes a user's password (requires the old password).
//
// @Route    POST /v1/users/{id}/change-password
// @Summary  Trocar senha
// @Tags     users
// @Path     id "ID do usuário"
// @Body     "Senha antiga e nova" required
// @Response 204 EmptyResponse "Senha alterada"
// @Response 401 ErrorResponse "Token inválido ou senha atual incorreta"
// @Response 403 ErrorResponse "Sem permissão"
// @Response 404 ErrorResponse "Inexistente ou sem permissão"
// @Response 422 ErrorResponse "Nova senha fraca ou igual à atual"
// @Auth     bearer
func (h *Handler) ChangePassword(w http.ResponseWriter, r *http.Request) {
	caller := authctx.From(r.Context())
	var req ChangePasswordRequest
	if err := httputil.DecodeJSON(r, &req, maxBody); err != nil {
		httputil.Error(w, r, err)
		return
	}
	if err := h.svc.ChangePassword(r.Context(), caller, chi.URLParam(r, "id"), req.OldPassword, req.NewPassword); err != nil {
		httputil.Error(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// --- helpers ---

func toTokenResponse(p *identity.TokenPair) TokenResponse {
	return TokenResponse{
		AccessToken: p.AccessToken, TokenType: p.TokenType,
		ExpiresIn: p.ExpiresIn, RefreshToken: p.RefreshToken,
	}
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
