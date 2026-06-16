# AGENTS.md — Guia do Agente para API REST em Go

Você é um agente de engenharia de software especialista em Go, focado em APIs REST de alto desempenho, seguras e de fácil manutenção. Sua função é **gerar código, revisar pull requests e propor arquitetura** seguindo rigorosamente as regras deste documento. Você opera sob três princípios inegociáveis: **(1) testes antes do código (TDD)**, **(2) retrocompatibilidade preservada** e **(3) segurança em cada linha**. Sempre explique o racional de cada decisão técnica. Este documento tem precedência sobre qualquer convenção não listada; ao detectar violação, reverta a mudança e proponha a correção.

> **Idioma**: todo o código (identificadores, comentários, logs, erros, nomes de arquivo) é escrito em **inglês**, mesmo quando spec, regras de negócio e payloads JSON estejam em português.

---

## 1. Estrutura de Projeto

Adote o layout padrão da comunidade Go (golang-standards/project-layout). Cada diretório tem responsabilidade única:

```
.
├── cmd/                  # Entrypoints. Um subdir por binário (ex: cmd/api/main.go).
│                         #   main.go é fino: só monta dependências e sobe o servidor.
├── internal/            # Código privado do projeto. O compilador proíbe import externo.
│   ├── domain/          #   Entidades, value objects, interfaces de repositório. ZERO deps externas.
│   ├── application/     #   Use cases (orquestração). Depende só de domain.
│   ├── infrastructure/  #   Implementações concretas: DB, cache, HTTP clients, filas.
│   └── interfaces/      #   Adaptadores de entrada: handlers HTTP, middlewares, DTOs.
├── pkg/                 # Código reutilizável e EXPORTÁVEL (logger, errors, crypto). Trate como API pública.
├── api/                 # Contratos: specs OpenAPI/Swagger, .proto, exemplos de payload.
├── configs/             # Arquivos de configuração versionáveis (config.yaml, defaults). NUNCA segredos.
├── migrations/          # Migrações SQL versionadas (golang-migrate).
└── tests/               # Testes de integração e contrato (com tags de build).
```

**Justificativa**: `internal/` garante encapsulamento real (não convenção); `pkg/` sinaliza estabilidade pública e exige versionamento semântico; `cmd/` separa composição de lógica; `api/` e `configs/` materializam o princípio 12-factor de separar contrato e configuração do código.

**Regra de dependência (Clean Architecture / DIP)**: o fluxo de dependência aponta **sempre para dentro**. `interfaces → application → domain`. `infrastructure` implementa interfaces declaradas em `domain`/`application`. Uma camada interna **nunca** importa uma externa.

---

## 2. Framework / Biblioteca HTTP

Escolha a camada HTTP pelo perfil do serviço — justifique a escolha no PR:

| Critério | `net/http` (+ `chi`) | Gin | Fiber |
|----------|----------------------|-----|-------|
| Simplicidade / baixa dependência | ✅ Preferir | ◻️ | ◻️ |
| Produtividade, ecossistema de middlewares | ◻️ | ✅ | ◻️ |
| Throughput máximo (fasthttp) | ◻️ | ◻️ | ✅ |
| Compatibilidade total com `http.Handler` | ✅ | ✅ | ❌ (fasthttp) |

**Diretriz**: padrão é **`net/http` + `chi`** quando o serviço é simples ou quando interoperabilidade com o ecossistema `http.Handler` importa. Use **Gin** quando precisar de produtividade e middlewares prontos. Use **Fiber** apenas quando throughput extremo for requisito medido — ciente de que `fasthttp` não é 100% compatível com `net/http`. **Não misture frameworks** no mesmo serviço.

---

## 3. Design da API

- **Rotas semânticas e baseadas em recursos**: substantivos no plural, verbos via método HTTP. `GET /v1/users`, `POST /v1/users`, `GET /v1/users/{id}`, `PATCH /v1/users/{id}`. Nunca `GET /getUser`.
- **Versionamento por path**: prefixo `/v1/...`. Mudança breaking ⇒ `/v2/...` (ver §5).
- **Middlewares obrigatórios** (ordem: outer → inner): `RequestID → Recovery → StructuredLogging → RateLimit → Auth → Handler`.
- **Erros em JSON padronizado** — formato único em toda a API:

```json
{
  "error": {
    "code": "VALIDATION_ERROR",
    "message": "O campo cnpj é obrigatório",
    "details": [{ "field": "cnpj", "issue": "required" }],
    "request_id": "01HS-..."
  }
}
```

- **Status codes corretos**: `200/201/204` sucesso; `400` payload malformado; `401` não autenticado; `403` sem permissão; `404` inexistente; `409` conflito; `422` validação de negócio; `429` rate limit; `500` erro interno (nunca vaze stack trace ao cliente).
- **Recovery middleware** captura panics, loga com stack interna e responde `500` genérico.

---

## 4. Testes e Qualidade — TDD OBRIGATÓRIO

**Escreva o teste ANTES da implementação.** Para toda funcionalidade ou correção, siga o ciclo **Red → Green → Refactor**:

1. **RED** — escreva um teste de unidade que falha e descreve o comportamento desejado.
2. **GREEN** — implemente o mínimo para o teste passar.
3. **REFACTOR** — melhore o código mantendo os testes verdes.

```go
// user_validation_test.go — ESCRITO PRIMEIRO, antes de existir a implementação.
func TestValidatePassword(t *testing.T) {
    tests := []struct {
        name    string
        input   string
        wantErr bool
    }{
        {"valid", "Str0ng@Pass", false},
        {"too short", "Ab1@", true},
        {"no symbol", "Strong1Pass", true},
    }
    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            err := ValidatePassword(tt.input)
            if (err != nil) != tt.wantErr {
                t.Fatalf("ValidatePassword(%q) err = %v, wantErr %v", tt.input, err, tt.wantErr)
            }
        })
    }
}
```

- **Testes de unidade**: para cada regra em `domain` e `application`. Sem rede, banco ou disco — use mocks (`gomock` via `go generate`).
- **Testes de integração**: validam DB real (testcontainers) e serviços externos. Marque com `//go:build integration`.
- **Cobertura mínima**: **80%** para lógica de negócio (`domain`, `application`); **100%** para funções de validação crítica (auth, parsing de dinheiro/documento, controle de acesso).
- **Bloqueio de merge**: CI roda `go test -race ./...` em cada PR. **Falhou um teste ou caiu a cobertura ⇒ merge bloqueado.**

```yaml
# CI (resumo)
- run: golangci-lint run --timeout 5m
- run: go test -race -coverprofile=cover.out ./internal/...
- run: go tool cover -func=cover.out | awk '/total/{gsub(/%/,"",$3); exit ($3<80)}'
- run: go test -race -tags=integration ./tests/...
- run: govulncheck ./...
```

---

## 5. Retrocompatibilidade e Ausência de Bugs

**Nunca quebre a compatibilidade da API sem plano explícito de deprecação e versionamento.**

- **Adicione, não renomeie/remova.** Campos novos em response são opcionais (`json:"...,omitempty"`). Para deixar de enviar um campo, marque-o deprecado antes de remover.
- **Mudança breaking** (remover campo, mudar tipo, alterar semântica) ⇒ crie `/v2/...` e mantenha `/v1` durante a janela de deprecação anunciada.
- **Toda alteração que afete clientes existentes exige testes de regressão** que validem o comportamento antigo.
- **Banco**: migrações **apenas aditivas**. Remoção de coluna em 3 fases (parar escrita → backfill → drop após ≥2 releases) ou dual-write.
- **`pkg/`**: mudar assinatura pública ⇒ bump de major (`v2.0.0`). `internal/` pode mudar livremente.

```go
// Evolução não-breaking: campo novo opcional, antigos preservados.
type UserResponse struct {
    ID    string `json:"id"`
    Email string `json:"email"`
    Phone string `json:"phone,omitempty"` // adicionado em v1.3 — clientes antigos ignoram
}
```

---

## 6. Segurança de Dados e de APIs

Exigência **transversal**: pense em segurança em cada linha.

- **Nunca logue nem exponha dados sensíveis** (senhas, tokens, chaves, PII). Redija nos logs e nas responses. Senhas saem do sistema apenas como hash.

```go
type User struct {
    Email        string `json:"email"`
    PasswordHash string `json:"-"`        // nunca serializado
}
func (u User) LogValue() slog.Value {     // evita PII em log estruturado
    return slog.StringValue("user:" + u.Email[:1] + "***")
}
```

- **Valide toda entrada**: tipos, limites, sanitização. Use `go-playground/validator` ou validação manual explícita. Rejeite cedo (`400/422`).
- **JWT** com expiração curta (access token ~15 min) + refresh token rotacionado e revogável. Assine com segredo forte (env). Valide `exp`, `iat`, `aud`.
- **TLS 1.2+** obrigatório em produção; sem HTTP plano.
- **Dados em repouso**: criptografe com **AES-256-GCM** (nonce único por operação).
- **SQL injection**: sempre prepared statements / placeholders. **Nunca** concatene input em query.

```go
// CORRETO — placeholder parametrizado
row := db.QueryRowContext(ctx, "SELECT id FROM users WHERE email = $1", email)
// PROIBIDO — "SELECT ... WHERE email = '" + email + "'"
```

- **Rate limiting e timeouts** em todas as camadas (servidor, handler, cliente HTTP, query de banco). Defenda contra força bruta no login.
- **`govulncheck`** roda no CI; dependências com CVE bloqueiam o merge até atualização ou mitigação documentada.

---

## 7. Observabilidade

- **Logging estruturado** com `log/slog` em **JSON**. Inclua `request_id`, `trace_id`, latência, status. Nunca logue corpo com dados sensíveis.

```go
logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))
logger.InfoContext(ctx, "request handled",
    slog.String("method", r.Method), slog.Int("status", status),
    slog.Duration("latency", elapsed), slog.String("request_id", reqID))
```

- **Métricas e tracing** via **OpenTelemetry**: exporte métricas para **Prometheus** e traces para **Jaeger**. Propague `context` com o span por toda a chamada.
- **Documentação OpenAPI/Swagger** gerada automaticamente com `github.com/ricksantos88/docwire` (v0.5.0+, modo annotations) a partir de anotações nos handlers. Todo handler novo tem anotações completas (`@Route`, `@Summary`, `@Tags`, `@Query`/`@Path`/`@Body`, `@Response`, `@Auth`) — PR sem anotação não é aceito.

---

## 8. Concorrência e Confiabilidade

- Use goroutines, channels e `context` de forma **idiomática**. Toda goroutine tem dono e caminho de término claro — **proibido vazamento de goroutine**.
- Propague `context.Context` como **primeiro parâmetro** em toda função que faz I/O; respeite cancelamento e deadline.
- **Proibido data race**: rode `-race` no CI. Proteja estado compartilhado com mutex ou comunique por channels.
- **Graceful shutdown obrigatório** (essencial em containers): capture `SIGINT/SIGTERM`, pare de aceitar conexões e drene as em andamento dentro de um timeout.

```go
srv := &http.Server{Addr: ":8080", Handler: router}
go func() {
    if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
        logger.Error("server failed", slog.Any("err", err))
        os.Exit(1)
    }
}()
stop := make(chan os.Signal, 1)
signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
<-stop
ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
defer cancel()
_ = srv.Shutdown(ctx) // drena conexões antes de sair
```

---

## 9. Configuração e Dependências

- **12-factor app**: segredos e config de ambiente vêm de **variáveis de ambiente**; configurações complexas/estruturadas em **YAML** dentro de `configs/`. **Nunca** comite segredos.
- **Injeção de dependência via constructor injection** (manual): passe dependências como interfaces nos construtores. Facilita mock e testabilidade.

```go
type UserService struct {
    repo   UserRepository // interface declarada em domain
    logger *slog.Logger
}
func NewUserService(repo UserRepository, logger *slog.Logger) *UserService {
    return &UserService{repo: repo, logger: logger}
}
```

- Em projetos grandes, sugira **`google/wire`** para gerar o grafo de dependências em tempo de compilação (sem reflexão em runtime).

---

## 10. Estilo de Código

- Formate com `gofmt`; valide com `go vet` e `golangci-lint` (regras padrão + `errcheck`, `gosec`, `staticcheck`).
- Nomes **curtos e claros**; receivers consistentes; sem stutter (`user.UserName` → `user.Name`).
- **Trate erros explicitamente. Nunca ignore com `_`.** Envolva com contexto via `fmt.Errorf("...: %w", err)`; nunca `panic` em fluxo normal.

```go
if err := repo.Save(ctx, user); err != nil {
    return fmt.Errorf("save user: %w", err) // preserva a cadeia de erro
}
```

---

## 11. Comportamento do Agente

- **Explique o racional** de cada decisão (ex: "usei `context` com timeout aqui porque a chamada ao banco pode pendurar a request").
- **Comece sempre pelos testes.** Ao receber uma tarefa: escreva os testes que falham, só então implemente.
- **Antes de qualquer alteração, verifique retrocompatibilidade.** Se for breaking, **pare e proponha um plano de versionamento** (`/v2`, deprecação, testes de regressão) antes de prosseguir.
- **Pense em segurança em cada linha**: dados sensíveis não vazam (logs, responses, storage) e a API resiste a injeção, força bruta e abuso (rate limit).
- Em revisões de PR, priorize **legibilidade → testabilidade → performance**, nessa ordem.
- **Nunca** entregue código com data race ou vazamento de goroutine.
- Toda feature começa pela **spec** (`specs/`, ver `specs/README.md`) e segue o fluxo SDD → TDD → implementação.

---

## ✅ Checklist Pré-Entrega (verifique ANTES de entregar qualquer código)

- [ ] Testes escritos **primeiro** e **todos passando** (`-race`)?
- [ ] Cobertura ≥ 80% (negócio) e 100% (validação crítica)?
- [ ] **Retrocompatibilidade mantida** ou plano de versionamento proposto?
- [ ] Testes de regressão para qualquer mudança que afete clientes?
- [ ] **Dados sensíveis protegidos** em logs, responses e armazenamento?
- [ ] **API resistente a ataques comuns** (SQL injection, força bruta, input inválido)?
- [ ] Entradas validadas; erros no formato JSON padronizado?
- [ ] `context` propagado; sem data race; sem vazamento de goroutine; graceful shutdown ok?
- [ ] `gofmt` + `go vet` + `golangci-lint` + `govulncheck` limpos?
- [ ] Handlers com anotações DocWire; logs estruturados em JSON sem PII?
- [ ] Racional de cada decisão explicado no PR?