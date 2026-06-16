# Feature: Documentação OpenAPI da API com DocWire (modo annotations)

> Status: `draft`
> Autor: time backend  ·  Data: 2026-06-14

## Objetivo
Gerar e servir a documentação **OpenAPI 3.0** da API a partir de **annotations**
embutidas nos doc-comments dos handlers, usando a biblioteca
[`github.com/ricksantos88/docwire`](https://github.com/ricksantos88/docwire), na versao v0.5.0 ou maior. A UI
(Swagger UI) fica em `GET /docwire/` e a spec JSON em `GET /docwire/doc.json`. A
documentação passa a ser **derivada do código** (a annotation vive ao lado do
handler), reduzindo divergência entre contrato e implementação.

> **Decisão de arquitetura**: esta feature adota o **modo annotations** do DocWire
> como gerador oficial de OpenAPI do projeto, **em linha com** o `AGENTS.md` §7 (que
> já cita `github.com/ricksantos88/docwire` no modo annotations). A regra do §7 —
> "documentação OpenAPI gerada automaticamente a partir de anotações nos handlers;
> PR sem anotação não é aceito" — é **preservada**, com as tags do DocWire
> (`@Route`, `@Summary`, `@Tags`, `@Query`/`@Path`/`@Body`, `@Response`, `@Auth`).
> O **modo programático** do DocWire (`engine.AddRoute`, `WithResponse`,
> `WithRequestBody`, ...) é **explicitamente proibido** nesta feature (RN01).

> **Nota de integração (lib real)**: o repositório `docwire` publica o módulo Go com
> path `github.com/ricksantos88/docwire` (pacotes `docwire`, `parser`,
> `adapters`). O `Engine.Handler()` serve a UI e a spec sob o prefixo
> **`/docwire/`** de forma **fixa** (não configurável na v0.5.0); por isso os caminhos
> desta spec são `/docwire/` e `/docwire/doc.json`. O parser keya as annotations pelo
> **nome da função/método** do handler (`RouteAnnotation.FuncName`), e
> `adapters.Load[H]` recebe um `registry map[string]H` (aqui `H = http.HandlerFunc`)
> + um `resolver func(typeName string) any`. O `@Body` carrega apenas
> `descrição + required|optional` (sem TypeName); o `resolver` mapeia os TypeNames de
> `@Response`.

## User Stories
- Como **consumidor da API** (front-end/integração), quero uma UI Swagger navegável e uma spec OpenAPI 3.0 para entender e testar os endpoints sem ler o código.
- Como **desenvolvedor backend**, quero documentar cada endpoint via annotations no próprio handler para que a doc evolua junto com o código e o PR seja barrado sem ela.
- Como **responsável de segurança**, quero que a spec não vaze dados sensíveis e que o endpoint de docs seja restringível em produção.

## Escopo
**Inclui:**
- Dependência `github.com/ricksantos88/docwire` e a configuração do `Engine`
  (`docwire.NewEngine` com `WithServer` e `WithSecurityScheme("bearer", docwire.BearerJWT())`).
- **Annotations** (`@Route`, `@Summary`, `@Desc`, `@Tags`, `@Query`, `@Path`,
  `@Body`, `@Response`, `@Auth`) em **todos** os handlers HTTP de `/v1` e nos de saúde.
- `Registry` de handlers (`map[string]http.HandlerFunc`), `parser.ParseDir` sobre o
  diretório de handlers e `adapters.Load` para parsear annotations e (opcionalmente) registrar rotas.
- `responseResolver` mapeando cada `TypeName` citado em `@Response` para o struct DTO real.
- Montagem das docs: `mux.Handle("/docwire/", engine.Handler())` → UI em `/docwire/`, spec em `/docwire/doc.json`.
- Struct tags de schema (`json`, `description`, `example`, `enum`, `format`) nos DTOs.
- Gate de acesso ao `/docwire/` por ambiente (RN08).

**Não inclui:** o **modo programático** do DocWire (proibido, RN01); geração de SDK
client; versionamento/publicação externa da spec (portal); testes de contrato
automatizados contra a spec (ficam para feature futura); alteração dos contratos da API.

## Modelos de Dados
Contratos formais em `data/_models/`. Resumo:

| Entidade | Schema | Descrição |
|----------|--------|-----------|
| `DocWireConfig` | `data/_models/docwire_config.schema.json` | Configuração do `Engine` (título, versão, servers, security schemes, path das docs, diretório-fonte das annotations). |
| `AnnotatedEndpoint` | `data/_models/annotated_endpoint.schema.json` | Contrato do bloco de annotations exigido por handler (tags obrigatórias/opcionais). |

## Regras de Negócio
- **RN01 — Somente annotations**: a documentação é construída **exclusivamente** pelo modo annotations (`parser.ParseDir` + `adapters.Load`). É **proibido** usar a API programática do DocWire (`engine.AddRoute`, `WithResponse`, `WithRequestBody`, `WithQueryParam`, ...). PR que introduza modo programático é rejeitado.
- **RN02 — Cobertura total**: **todo** handler exposto (rotas `/v1/*` e `/healthz`, `/readyz`) possui bloco de annotations com, no mínimo, `@Route` (obrigatório), `@Summary`, `@Tags` e ao menos um `@Response`. Handler sem annotation ⇒ PR barrado (herda a regra do AGENTS.md §7).
- **RN03 — Segurança declarada**: endpoints autenticados declaram `@Auth bearer`; endpoints públicos (`/v1/register`, `/v1/auth/login`, `/v1/auth/refresh`, `/healthz`, `/readyz`) **não** declaram `@Auth`.
- **RN04 — Security scheme único**: o `Engine` registra o esquema `bearer` via `docwire.BearerJWT()`, coerente com o JWT da feature `02`.
- **RN05 — Resolver completo**: todo `TypeName` referenciado em `@Response`/`@Body` tem entrada correspondente no `responseResolver`, retornando o struct DTO real. `TypeName` sem mapeamento ⇒ build/boot falha (fail-fast).
- **RN06 — Erros documentados**: respostas de erro usam o envelope padronizado (`pkg/httputil`/`pkg/apperrors`) e são declaradas via `@Response <code> ErrorResponse "<desc>"` para os códigos aplicáveis (`400/401/403/404/409/422/429/500`).
- **RN07 — Sem dado sensível na spec**: `example`/descrições **nunca** contêm senhas, tokens, segredos ou PII real (AGENTS.md §6). O campo de senha permanece com `json:"-"` e ausente da spec.
- **RN08 — Exposição controlada**: em `development`/`staging` o `/docwire/` é público; em `production` é **restrito** (atrás de auth/rede interna ou desabilitado por flag `DOCS_ENABLED`), para não expor a superfície da API. O default em produção é **desabilitado**.
- **RN09 — Fonte única de parsing**: o `parser.ParseDir` aponta para o diretório dos handlers (`internal/interfaces/http/handler`); annotations vivem **somente** nos doc-comments dos handlers, não duplicadas em outro lugar.

## Validações Técnicas
- `@Route`: formato `METHOD /path` (método HTTP válido + path iniciando com `/`); **obrigatório** por handler.
- `@Tags`: lista separada por vírgula, não vazia.
- `@Query`: `name "desc" required|optional`.
- `@Path`: `name "desc"` (sempre obrigatório).
- `@Body`: `"desc" required|optional` — citar o `TypeName` resolvido no resolver.
- `@Response`: `code TypeName "desc"`, repetível; `code` é status HTTP válido.
- `@Auth`: nome de esquema registrado no `Engine` (apenas `bearer` nesta feature).
- `DocWireConfig.title`/`version`: não vazios; `version` segue SemVer (`v1.0.0`).
- `servers[]`: ao menos 1 (URL + descrição).
- Struct tags de schema (`description`, `example`, `enum`, `format`) opcionais, mas `example` sem segredos (RN07).

## Regras de Acesso (AuthZ)
| Endpoint | Método | Auth | Ambiente |
|----------|--------|------|----------|
| `/docwire/` (Swagger UI) | `GET` | público em dev/staging · restrito/desabilitado em prod (RN08) | todos |
| `/docwire/doc.json` (OpenAPI 3.0) | `GET` | idem `/docwire/` | todos |

> Os endpoints de negócio documentados mantêm as regras de AuthZ das features `02`/`03`;
> esta feature **não** altera contratos nem permissões — apenas os descreve.

## Contratos de API
- `GET /docwire/` → `200` Swagger UI (HTML) com todos os endpoints anotados.
- `GET /docwire/doc.json` → `200` documento **OpenAPI 3.0** (JSON) válido, contendo:
  - `info.title`/`info.version` da `DocWireConfig`;
  - `servers[]`;
  - `securitySchemes.bearer` (HTTP bearer/JWT);
  - todas as rotas `/v1/*` + saúde, com `summary`, `tags`, parâmetros, request body e responses derivados das annotations.
- Em produção com docs desabilitadas: `/docwire/*` → `404` (não revela a existência da doc).

### Exemplo de annotation (modo obrigatório)
```go
// CreateCompany cadastra uma empresa matriz e vincula o criador.
//
// @Route    POST /v1/companies
// @Summary  Criar empresa
// @Tags     companies
// @Body     "Dados cadastrais/fiscais da empresa" required
// @Response 201 CompanyResponse "Empresa criada"
// @Response 422 ErrorResponse   "Validação"
// @Response 409 ErrorResponse   "CNPJ duplicado"
// @Auth     bearer
func (h *CompanyHandler) CreateCompany(w http.ResponseWriter, r *http.Request) { ... }
```

## Critérios de Aceitação
> Cada item mapeia para ≥1 cenário em `acceptance.feature`.

- [ ] `GET /docwire/` retorna a UI Swagger com todos os endpoints `/v1` + saúde.
- [ ] `GET /docwire/doc.json` retorna um documento OpenAPI 3.0 válido.
- [ ] A documentação é gerada **apenas** via annotations (`parser.ParseDir` + `adapters.Load`); nenhuma chamada ao modo programático existe no código.
- [ ] Todo handler exposto possui `@Route` + `@Summary` + `@Tags` + ≥1 `@Response`.
- [ ] Endpoints autenticados aparecem com o esquema `bearer`; públicos aparecem sem segurança.
- [ ] Todo `TypeName` de `@Response`/`@Body` resolve para um DTO real (resolver completo); ausência falha no boot.
- [ ] A spec **não** contém senha/token/segredo (campo de senha ausente).
- [ ] Em `production` com docs desabilitadas, `/docwire/*` retorna `404`.
- [ ] Respostas de erro estão documentadas com `ErrorResponse` nos códigos aplicáveis.

## Dependências / Riscos
- Depende das features `01` (servidor/router, `chi` compatível com `net/http`), `02` e `03` (handlers/DTOs a serem anotados).
- Stack: `github.com/ricksantos88/docwire` (core sem deps externas), `parser`, `adapters`.
- **Alinhamento com AGENTS.md §7** (que cita `github.com/ricksantos88/docwire`, modo annotations): a regra "handler sem anotação não é aceito" é mantida com as tags do DocWire.
- Risco: **exposição da superfície da API em produção** → mitigado por RN08 (gate por ambiente/flag, default desabilitado).
- Risco: **vazamento de PII/segredo em `example`** → mitigado por RN07 e revisão de PR.
- Risco: **drift resolver ↔ annotations** (TypeName sem struct) → mitigado por fail-fast no boot (RN05).
- Retrocompat (AGENTS.md §5): feature puramente aditiva (nova rota de docs); não altera contratos `/v1` existentes.
