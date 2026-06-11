# agents.md - Backend Go

## 1. Propósito
Este documento define as regras, padrões e fluxos obrigatórios para qualquer agente (humano ou IA) que desenvolva features neste projeto backend Go. O objetivo é garantir **qualidade, escalabilidade, rastreabilidade e retrocompatibilidade**.

## 2. Stack e Ferramentas
- **Linguagem**: Go 1.21+
- **Gerenciamento de dependências**: Go Modules
- **Testes**: `testing` padrão + `testify` (assert/suite) + `gomock` para mocks
- **Banco de dados**: PostgreSQL (isolado por repositórios)
- **Migrações**: `golang-migrate`
- **API**: REST (gin/echo) ou gRPC (definir por módulo)
- **Injeção de dependência**: manual (construtores)
- **Validação**: `go-playground/validator`
- **Linter**: `golangci-lint` (configuração rígida)
- **Coverage mínimo**: 85% (pacotes de domínio e aplicação)

## 3. Arquitetura (Clean + DDD)
Seguimos **Clean Architecture** com 4 camadas físicas, dentro do monorepo:

```
├── cmd/                  # Entrypoints (servidores, CLI)
│   └── api/              # main.go da API REST
├── internal/             # Código privado do projeto (não exportável)
│   ├── domain/           # Entidades, value objects, aggregates, repositories interfaces
│   ├── application/      # Use cases (orquestração de domínio)
│   ├── infrastructure/   # Implementações concretas (DB, cache, HTTP client, etc.)
│   └── interfaces/       # Adaptadores de entrada (handlers, controllers, gRPC)
├── pkg/                  # Código reutilizável (exportável) – ex: logger, errors
├── tests/                # Testes de integração e contrato
│   ├── integration/
│   └── contract/
├── migrations/           # SQL migrações
└── .github/workflows/    # CI com testes, lint, coverage
```

### Regras de dependência entre camadas:
- **Domain** → sem dependências externas.
- **Application** → depende apenas de Domain (interfaces de repositórios definidas em domain).
- **Infrastructure** → implementa interfaces de Domain/Application (DB, cache, etc.).
- **Interfaces (Handlers)** → depende de Application (use cases).
- Nunca uma camada externa (infra) define interfaces esperadas por uma interna. Respeito ao **Dependency Inversion**.

## 4. Desenvolvimento Orientado a Testes (TDD)
**Toda nova feature deve seguir os passos do TDD**:

1. **Escreva um teste unitário que falha** (RED)
2. **Implemente o mínimo para passar** (GREEN)
3. **Refatore** mantendo os testes verdes (REFACTOR)

### Tipos de testes obrigatórios:
- **Unitários**: para cada função/regra de negócio em `domain` e `application`. 
  - Sem chamadas reais a banco, rede ou sistema de arquivos. 
  - Uso de mocks (gerados com `gomock` via `go generate`).
- **Integração**: para repositórios concretos (DB real em container) e API.
- **Contrato** (para APIs REST/gRPC): assegura que mudanças internas não quebram clientes.

### Exigência de CI:
- `go test -race -coverprofile=coverage.out ./...` falha se cobertura < 85% **nas pastas domain e application**.
- Testes de integração rodam em pipeline separado (ou com `-short` para PRs).

## 5. Proibição de Bugs em Novas Features
**Qualquer nova feature deve**:

- Ter **todos os testes unitários de domínio/application escritos ANTES da implementação** (TDD estrito).
- Ser coberta por **testes de integração** que validem a interação com infra real (banco, etc.) antes do merge.
- Passar por **revisão dupla**: um segundo agente deve validar a existência de testes para cada critério de aceitação.
- Usar **feature flags** (ex: `go-feature-flag`) para releases graduais – a feature só pode ser ativada em produção após **7 dias com observabilidade** (logs, métricas) em ambiente de staging.
- Nunca quebrar endpoints existentes (ver seção de retrocompatibilidade).

## 6. Retrocompatibilidade Obrigatória
**Toda mudança (feature, refactor, bugfix) deve manter compatibilidade com versões anteriores**, a menos que explicitamente versionada.

### Regras:
- **API REST**: 
  - Novos campos em JSON são opcionais (`omitempty`).
  - Remover campos exige nova rota (`/v2/resource`).
  - Mudar tipo de campo → nova rota.
  - Novos endpoints não afetam antigos.
- **gRPC**:
  - Usar `protobuf` com `optional` e never reutilizar field numbers.
  - Quebra de compatibilidade exige novo serviço.
- **Banco de dados**:
  - Migrações **apenas aditivas** (ADD column, NEW table) ou com estratégia de dual-write + backfill.
  - Remover coluna → 3 fases: (1) parar escrita, (2) backfill, (3) drop column após no mínimo 2 releases.
- **Módulos Go**:
  - Alteração de assinatura de função pública em `pkg/` exige `+major` version tag (ex: `v2.0.0`).
  - Funções internas (`internal/`) podem mudar livremente, pois não são acessíveis externamente.

## 7. Estrutura de uma Nova Feature (SDD + TDD + Clean Arch)
Sempre que uma feature for implementada, crie os seguintes arquivos (na ordem de execução):

1. **Specs** (dentro de `docs/specs/feature_X/`)
   - `spec.md` – user stories, regras de negócio, critérios de aceitação.
   - `acceptance.feature` – cenários Gherkin (para testes BDD opcionais, mas úteis).
2. **Testes unitários** (em `internal/domain/` e `internal/application/`):
   - `*_test.go` com casos de sucesso, falha e edge.
3. **Implementação**:
   - Entities, value objects em `domain`.
   - Interfaces de repositório em `domain`.
   - Use cases em `application`.
   - Repositórios concretos em `infrastructure`.
   - Handlers/controllers em `interfaces`.
4. **Testes de integração** (`tests/integration/`):
   - Para cada rota/use case, valide com banco real (testcontainers).
5. **Documentação da API** com `swaggor`:
   - Todo handler HTTP deve ter anotações `swaggor` no doc-comment antes do merge.
   - Usar `@Auth bearer` em endpoints protegidos, `@Tags` para agrupamento, `@Response` para cada status possível.
   - Swagger UI montado em `/swaggor/` e spec JSON em `/swaggor/doc.json`.
   - Exemplo obrigatório de anotação:
     ```go
     // CreateUser handles user creation.
     //
     // @Route    POST /users
     // @Summary  Create User
     // @Tags     users
     // @Body     CreateUserRequest
     // @Response 201 UserResponse  "Created"
     // @Response 403 ErrorResponse "Forbidden"
     // @Response 422 ErrorResponse "Validation error"
     // @Auth     bearer
     func CreateUser(w http.ResponseWriter, r *http.Request) { ... }
     ```
6. **Feature flag** (opcional, mas recomendado para mudanças críticas).

## 8. Exemplo de Commit e Pull Request
- **Commits**: `feat(auth): add login use case with TDD`
- **PR deve conter**:
  - Link para a `spec.md` da feature.
  - Evidência de cobertura de testes (print ou badge).
  - Checklist de retrocompatibilidade:
    - [ ] Não quebra endpoints existentes.
    - [ ] Migrações são aditivas.
    - [ ] Adicionado fallback ou versão nova se breaking change.
  - Rodou `golangci-lint run` localmente.

## 9. Ferramentas de Garantia (CI obrigatório)
```yaml
# .github/workflows/ci.yml (resumo)
- name: Lint
  run: golangci-lint run --timeout 5m
- name: Unit tests + coverage
  run: go test -race -coverprofile=coverage.out ./internal/domain/... ./internal/application/...
- name: Enforce coverage
  run: go tool cover -func=coverage.out | grep total | awk '{print $3}' | sed 's/%//' | xargs -I {} bash -c 'test {} -ge 85'
- name: Integration tests
  run: go test -tags=integration ./tests/integration/...
- name: API contract (optional)
  run: go test ./tests/contract/...
```

## 10. Comportamento do Agente (IA ou Humano)
- **Todo código deve ser escrito em inglês**: nomes de variáveis, funções, tipos, constantes, comentários de código, mensagens de log, erros e nomes de arquivos — mesmo que a spec, user story ou critérios de aceitação estejam em português.

Nunca aceitar um PR que não tenha testes unitários para a nova lógica.

Nunca propor mudança que remova campo ou mude assinatura de API pública sem versionamento.

Sempre que iniciar uma feature, primeiro crie os arquivos spec.md e acceptance.feature (se aplicável) e compartilhe com o solicitante.

Sempre que encontrar um bug, primeiro escreva um teste que falha reproduzindo o bug, depois corrija.

Sempre documente decisões de arquitetura no diretório docs/decisions/ (ADR - Architecture Decision Record).

- **Todo novo endpoint HTTP deve ter anotações `swaggor` no doc-comment do handler** — `@Route`, `@Summary`, `@Tags`, `@Body` (se aplicável), `@Response` para cada status, e `@Auth bearer` se protegido. PR sem anotações completas não deve ser aceito.

Este documento tem precedência sobre qualquer outra convenção não listada aqui.
Qualquer agente que violar estas regras deverá reverter a mudança e abrir um PR corrigindo.