package router

import (
	"log"
	"net/http"

	appauth "github.com/customer-hub/support-backend/internal/application/auth"
	"github.com/customer-hub/support-backend/internal/domain/company"
	"github.com/customer-hub/support-backend/internal/domain/user"
	"github.com/customer-hub/support-backend/internal/interfaces/http/handler"
	"github.com/customer-hub/support-backend/internal/interfaces/http/middleware"
	"github.com/customer-hub/support-backend/pkg/httputil"
	"github.com/go-chi/chi/v5"
	chimiddleware "github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
	"github.com/ricksantos88/swaggor"
	"github.com/ricksantos88/swaggor/adapters"
	"github.com/ricksantos88/swaggor/parser"
)

func New(
	registryH *handler.RegistryHandler,
	authH *handler.AuthHandler,
	companyH *handler.CompanyHandler,
	userH *handler.UserHandler,
	serverURL string,
) http.Handler {
	engine := swaggor.NewEngine(
		"Customer Hub Support API",
		"1.0.0",
		swaggor.WithDescription("Backend API for managing companies, users, and authentication."),
		swaggor.WithServer(serverURL, "Development"),
		swaggor.WithSecurityScheme("bearer", swaggor.BearerJWT()),
	)

	routes, err := parser.ParseDir("./internal/interfaces/http/handler")
	if err != nil {
		log.Printf("swaggor: failed to parse handler annotations: %v", err)
	}

	registry := map[string]http.HandlerFunc{
		"Register":             registryH.Register,
		"Login":                authH.Login,
		"Refresh":              authH.Refresh,
		"Logout":               authH.Logout,
		"ListCompanies":        companyH.ListCompanies,
		"GetCompany":           companyH.GetCompany,
		"CreateCompany":        companyH.CreateCompany,
		"UpdateCompany":        companyH.UpdateCompany,
		"PartialUpdateCompany": companyH.PartialUpdateCompany,
		"DeleteCompany":        companyH.DeleteCompany,
		"ListUsers":            userH.ListUsers,
		"GetUser":              userH.GetUser,
		"CreateUser":           userH.CreateUser,
		"UpdateUser":           userH.UpdateUser,
		"PartialUpdateUser":    userH.PartialUpdateUser,
		"DeleteUser":           userH.DeleteUser,
	}

	var publicRoutes, protectedRoutes []parser.RouteAnnotation
	for _, route := range routes {
		if len(route.Auth) > 0 {
			protectedRoutes = append(protectedRoutes, route)
		} else {
			publicRoutes = append(publicRoutes, route)
		}
	}

	r := chi.NewRouter()
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   []string{"*"},
		AllowedMethods:   []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type"},
		AllowCredentials: false,
		MaxAge:           300,
	}))
	r.Use(chimiddleware.RequestID)
	r.Use(chimiddleware.RealIP)
	r.Use(chimiddleware.Logger)
	r.Use(chimiddleware.Recoverer)

	r.Handle("/swaggor/*", engine.Handler())
	r.Handle("/swaggor/", engine.Handler())

	adapters.Load(engine, publicRoutes, registry, responseResolver,
		func(method, path string, h http.HandlerFunc) {
			r.Method(method, path, h)
		},
	)

	r.Group(func(gr chi.Router) {
		gr.Use(middleware.Authenticate)
		adapters.Load(engine, protectedRoutes, registry, responseResolver,
			func(method, path string, h http.HandlerFunc) {
				gr.Method(method, path, h)
			},
		)
	})

	// swaggor's @Body annotation does not carry a type name, so the adapter cannot
	// resolve per-endpoint request body schemas. Patch auth routes directly so the
	// spec shows the correct typed input fields.
	patchAuthSpec(engine)

	return r
}

func patchAuthSpec(engine *swaggor.Engine) {
	errResp := httputil.ErrorResponse{}
	tokenPair := appauth.TokenPair{}

	engine.AddRoute("/auth/login", "POST", "User Login",
		"Validates credentials and returns access_token (15min) + refresh_token (7d).",
		swaggor.WithTags("auth"),
		swaggor.WithRequestBody("Login credentials", true, handler.LoginRequest{}),
		swaggor.WithResponse(200, "Authenticated", tokenPair),
		swaggor.WithResponse(401, "Invalid credentials", errResp),
		swaggor.WithResponse(403, "Account disabled", errResp),
		swaggor.WithResponse(422, "Validation error", errResp),
	)

	engine.AddRoute("/auth/refresh", "POST", "Refresh Token",
		"Validates refresh_token, revokes it, and issues a new token pair.",
		swaggor.WithTags("auth"),
		swaggor.WithRequestBody("Refresh token", true, handler.RefreshRequest{}),
		swaggor.WithResponse(200, "New token pair", tokenPair),
		swaggor.WithResponse(401, "Token expired or revoked", errResp),
	)
}

type companyListResponse struct {
	Data []company.Company `json:"data"`
	Meta httputil.Meta     `json:"meta"`
}

type userListResponse struct {
	Data []user.User   `json:"data"`
	Meta httputil.Meta `json:"meta"`
}

func responseResolver(typeName string) any {
	switch typeName {
	case "Company":
		return company.Company{}
	case "CompanyListResponse":
		return companyListResponse{}
	case "User":
		return user.User{}
	case "UserListResponse":
		return userListResponse{}
	case "TokenPair":
		return appauth.TokenPair{}
	case "ErrorResponse":
		return httputil.ErrorResponse{}
	}
	return nil
}
