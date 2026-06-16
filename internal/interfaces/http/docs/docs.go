// Package docs wires the OpenAPI documentation for the API using DocWire in
// annotations mode (spec 05). The spec is built exclusively from the handler
// doc-comment annotations via parser.ParseDir + adapters.Load — the programmatic
// API (engine.AddRoute/WithResponse/...) is never called here (RN01).
package docs

import (
	"fmt"
	"net/http"

	"github.com/gwtech/customer-hub-support-backend/internal/interfaces/http/companyhttp"
	"github.com/gwtech/customer-hub-support-backend/internal/interfaces/http/health"
	"github.com/gwtech/customer-hub-support-backend/internal/interfaces/http/userhttp"
	"github.com/ricksantos88/docwire"
	"github.com/ricksantos88/docwire/adapters"
	"github.com/ricksantos88/docwire/parser"
)

// ErrorResponse is the standardized error envelope, documented in the spec
// (AGENTS.md §3). It mirrors pkg/httputil's wire format. No secrets/PII (RN07).
type ErrorResponse struct {
	Error ErrorBody `json:"error"`
}

// ErrorBody is the inner error object.
type ErrorBody struct {
	Code      string       `json:"code" example:"VALIDATION_ERROR"`
	Message   string       `json:"message" example:"O campo cnpj é obrigatório"`
	Details   []FieldIssue `json:"details,omitempty"`
	RequestID string       `json:"request_id,omitempty"`
}

// FieldIssue documents a single field validation problem.
type FieldIssue struct {
	Field string `json:"field" example:"cnpj"`
	Issue string `json:"issue" example:"required"`
}

// EmptyResponse documents a 204-no-content style response.
type EmptyResponse struct{}

// SourceDirs are the handler directories parsed for annotations (RN09). The doc
// annotations live only in these handler doc-comments, nowhere else.
var SourceDirs = []string{
	"./internal/interfaces/http/userhttp",
	"./internal/interfaces/http/companyhttp",
	"./internal/interfaces/http/health",
}

// responseResolver maps each TypeName referenced in @Response/@Body annotations to
// the real DTO struct, so DocWire can infer the JSON schema (RN05). A TypeName
// without a mapping makes BuildSpec fail at boot (fail-fast).
func responseResolver(typeName string) any {
	switch typeName {
	// identity
	case "UserResponse":
		return userhttp.UserResponse{}
	case "TokenResponse":
		return userhttp.TokenResponse{}
	case "PaginatedUsers":
		return userhttp.PaginatedUsers{}
	// companies
	case "CompanyResponse":
		return companyhttp.CompanyResponse{}
	case "BranchResponse":
		return companyhttp.BranchResponse{}
	case "PaginatedCompanies":
		return companyhttp.PaginatedCompanies{}
	case "PaginatedBranches":
		return companyhttp.PaginatedBranches{}
	case "LinkResponse":
		return companyhttp.LinkResponse{}
	// health
	case "HealthResponse":
		return health.Response{}
	// shared
	case "ErrorResponse":
		return ErrorResponse{}
	case "EmptyResponse", "":
		return EmptyResponse{}
	}
	return nil
}

// bodyResolver maps each annotated handler that declares an @Body to its request
// DTO, so DocWire can infer the request body JSON schema (the input fields shown
// in the UI). DocWire v0.5.0's @Body annotation carries no TypeName and its
// adapter resolves the body via the constant "Body" key, so the route→DTO match
// is done by parse order in BuildSpecFrom; this map only needs the func name.
// A handler with an @Body but no mapping here fails the build (fail-fast, RN05).
func bodyResolver(funcName string) any {
	switch funcName {
	// identity (userhttp)
	case "Register":
		return userhttp.RegisterRequest{}
	case "Login":
		return userhttp.LoginRequest{}
	case "Refresh":
		return userhttp.RefreshRequest{}
	case "Create":
		return userhttp.CreateUserRequest{}
	case "Update":
		return userhttp.UpdateUserRequest{}
	case "ChangePassword":
		return userhttp.ChangePasswordRequest{}
	// companies (companyhttp)
	case "CreateCompany", "UpdateCompany":
		return companyhttp.CompanyRequest{}
	case "CreateBranch":
		return companyhttp.BranchRequest{}
	case "LinkUsers":
		return companyhttp.LinkUsersRequest{}
	}
	return nil
}

// handlerRegistry lists every annotated handler function name (RN02 coverage).
// Routes are already wired by features 01-03 via chi, so adapters.Load uses a
// no-op register; the registry exists so a missing/typo'd handler annotation
// fails fast at boot rather than producing an undocumented gap.
func handlerRegistry() map[string]http.HandlerFunc {
	noop := func(http.ResponseWriter, *http.Request) {}
	names := []string{
		// identity (userhttp)
		"Register", "Login", "Refresh", "Create", "List", "Get", "Update", "Delete", "ChangePassword",
		// companies (companyhttp)
		"CreateCompany", "ListCompanies", "GetCompany", "UpdateCompany", "DeleteCompany",
		"ListCompanyUsers", "LinkUsers", "UnlinkUser", "CreateBranch", "ListBranches", "ListClientCompanies",
		// health
		"Live", "Ready",
	}
	reg := make(map[string]http.HandlerFunc, len(names))
	for _, n := range names {
		reg[n] = noop
	}
	return reg
}

// BuildEngine constructs the DocWire engine with the API metadata, the local
// server entry and the bearer/JWT security scheme (spec 05 RN04).
func BuildEngine(serverURL string) *docwire.Engine {
	return docwire.NewEngine(
		"Customer Hub Support API", "v1.0.0",
		docwire.WithDescription("API REST de suporte: identidade, empresas e filiais."),
		docwire.WithServer(serverURL, "Servidor"),
		docwire.WithSecurityScheme("bearer", docwire.BearerJWT()),
	)
}

// BuildSpec parses the handler annotations from the default source dirs (RN09)
// and loads them into the engine.
func BuildSpec(engine *docwire.Engine) error {
	return BuildSpecFrom(engine, SourceDirs)
}

// BuildSpecFrom parses the handler annotations from the given dirs and loads them
// into the engine (annotations mode, RN01). It fails fast when a handler in an
// annotation is missing from the registry or a TypeName cannot be resolved.
func BuildSpecFrom(engine *docwire.Engine, dirs []string) error {
	registry := handlerRegistry()
	register := func(method, path string, h http.HandlerFunc) {} // routing done by chi

	var allRoutes []parser.RouteAnnotation
	for _, dir := range dirs {
		routes, err := parser.ParseDir(dir)
		if err != nil {
			return fmt.Errorf("parse annotations in %s: %w", dir, err)
		}
		allRoutes = append(allRoutes, routes...)
	}

	// DocWire's adapter resolves every request body through the constant key
	// "Body" (the @Body annotation has no TypeName in v0.5.0). Pre-resolve each
	// route's request DTO in the exact order adapters.Load consumes them and hand
	// them out sequentially, so every operation gets its own input schema instead
	// of an empty body. Fail fast when an @Body has no mapped DTO (RN05).
	bodies := make([]any, 0, len(allRoutes))
	for _, r := range allRoutes {
		if r.Body == nil {
			continue
		}
		model := bodyResolver(r.FuncName)
		if model == nil {
			return fmt.Errorf("docwire: handler %q declares @Body but has no request DTO in bodyResolver (RN05)", r.FuncName)
		}
		bodies = append(bodies, model)
	}

	bodyIdx := 0
	resolve := func(typeName string) any {
		if typeName == "Body" {
			b := bodies[bodyIdx]
			bodyIdx++
			return b
		}
		return responseResolver(typeName)
	}

	for _, res := range adapters.Load(engine, allRoutes, registry, resolve, register) {
		if res.Err != nil {
			return fmt.Errorf("docwire load: %w", res.Err)
		}
	}
	return nil
}
