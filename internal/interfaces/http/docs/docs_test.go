package docs

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// repoDir returns the absolute path of a handler source dir, independent of the
// test's working directory.
func repoRoot(t *testing.T) string {
	t.Helper()
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("cannot resolve caller")
	}
	// this file: <root>/internal/interfaces/http/docs/docs_test.go
	return filepath.Clean(filepath.Join(filepath.Dir(file), "../../../.."))
}

func buildTestSpec(t *testing.T) map[string]any {
	t.Helper()
	root := repoRoot(t)
	dirs := []string{
		filepath.Join(root, "internal/interfaces/http/userhttp"),
		filepath.Join(root, "internal/interfaces/http/companyhttp"),
		filepath.Join(root, "internal/interfaces/http/health"),
	}
	engine := BuildEngine("http://localhost:8080")
	if err := BuildSpecFrom(engine, dirs); err != nil {
		t.Fatalf("BuildSpecFrom failed (RN05 fail-fast or parse error): %v", err)
	}

	// Render the served spec JSON and decode it generically.
	req := httptest.NewRequest(http.MethodGet, "/docwire/doc.json", nil)
	rec := httptest.NewRecorder()
	engine.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("doc.json status = %d", rec.Code)
	}
	var spec map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &spec); err != nil {
		t.Fatalf("invalid spec JSON: %v", err)
	}
	return spec
}

func TestSpec_OpenAPIAndSecurity(t *testing.T) {
	spec := buildTestSpec(t)

	if v, _ := spec["openapi"].(string); !strings.HasPrefix(v, "3.0") {
		t.Errorf("openapi version = %v, want 3.0.x", spec["openapi"])
	}
	info, _ := spec["info"].(map[string]any)
	if info["version"] == nil || info["version"] == "" {
		t.Error("info.version must be present")
	}
	comps, _ := spec["components"].(map[string]any)
	schemes, _ := comps["securitySchemes"].(map[string]any)
	if _, ok := schemes["bearer"]; !ok {
		t.Error("components.securitySchemes must contain 'bearer' (RN04)")
	}
}

func TestSpec_CoversKeyEndpoints(t *testing.T) {
	spec := buildTestSpec(t)
	paths, _ := spec["paths"].(map[string]any)

	want := []string{
		"/v1/register", "/v1/auth/login", "/v1/auth/refresh",
		"/v1/users", "/v1/users/{id}",
		"/v1/companies", "/v1/companies/{id}",
		"/v1/branches", "/healthz", "/readyz",
	}
	for _, p := range want {
		if _, ok := paths[p]; !ok {
			t.Errorf("spec missing documented path %q (RN02 coverage)", p)
		}
	}
}

func TestSpec_AuthenticatedVsPublic(t *testing.T) {
	spec := buildTestSpec(t)
	paths, _ := spec["paths"].(map[string]any)

	// POST /v1/companies must declare bearer security (RN03).
	companies, _ := paths["/v1/companies"].(map[string]any)
	post, _ := companies["post"].(map[string]any)
	if _, ok := post["security"]; !ok {
		t.Error("POST /v1/companies must declare security (bearer)")
	}

	// POST /v1/auth/login (public) must NOT declare security.
	login, _ := paths["/v1/auth/login"].(map[string]any)
	loginPost, _ := login["post"].(map[string]any)
	if _, ok := loginPost["security"]; ok {
		t.Error("public POST /v1/auth/login must not declare security (RN03)")
	}
}
