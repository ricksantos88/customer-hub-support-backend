# Feature: Cadastro e Gestão de Usuários com Roles, JWT e Hierarquia

> Status: `draft`
> Autor: time backend  ·  Data: 2026-06-13

## Objetivo
Entregar o módulo de identidade da API: cadastro de usuários, autenticação via JWT
(access + refresh token) e um modelo de autorização baseado em papéis (`master`,
`admin`, `manager`, `client`) com hierarquia de criação e escopo de visibilidade. É a
primeira feature de negócio sobre a infraestrutura da feature `01`; habilita login,
controle de acesso e a base de relacionamento (`manager_id`) que as features de
negócio futuras (cadastros operacionais) irão consumir.

## User Stories
- Como **visitante**, quero me registrar publicamente como `manager` para começar a usar o sistema sem depender de um administrador.
- Como **master**, quero criar usuários `master`/`admin` para administrar os donos do sistema.
- Como **admin**, quero criar `manager`/`client` para montar a base operacional.
- Como **manager**, quero criar `client` e ver/gerenciar apenas os usuários que eu criei.
- Como **usuário autenticado**, quero obter um access token e renová-lo via refresh token sem refazer login a cada expiração.
- Como **usuário**, quero trocar minha senha informando a senha antiga, para manter minha conta segura.
- Como **operador**, quero que a remoção seja lógica (`active=false`), preservando histórico e bloqueando login do inativado.

## Escopo
**Inclui:**
- Entidade `User` (tabela `users`) com role, hierarquia (`manager_id`) e soft delete.
- Registro público (`POST /v1/register`) que força `role=manager`.
- Autenticação JWT: `POST /v1/auth/login` e `POST /v1/auth/refresh`.
- CRUD autenticado de usuários sob hierarquia de papéis (`/v1/users`...).
- Troca de senha dedicada (`POST /v1/users/{id}/change-password`).
- Middlewares de autenticação (validação JWT) e autorização (RBAC + escopo).
- Refresh token persistido e revogável; rate limiting nos endpoints públicos.

**Não inclui:** recuperação de senha por e-mail ("esqueci minha senha"), verificação
de e-mail, MFA/2FA, SSO/OAuth externo, gestão de permissões granulares por recurso
(além das roles), e entidades de negócio que usarão `manager_id`. Ficam para features
seguintes.

## Modelos de Dados
Contratos formais em `data/_models/`. Resumo:

| Entidade | Schema | Descrição |
|----------|--------|-----------|
| `User` | `data/_models/user.schema.json` | Usuário do sistema (persistência + response, sem senha). |
| `RegisterRequest` | `data/_models/register_request.schema.json` | Payload do registro público (role forçada a `manager`). |
| `UserCreateRequest` | `data/_models/user_create_request.schema.json` | Payload de criação autenticada (com `role`). |
| `LoginRequest` / `TokenPair` | `data/_models/auth.schema.json` | Credenciais e par de tokens emitido. |

### Tabela `users`

| Coluna | Tipo | Constraints | Notas |
|--------|------|-------------|-------|
| `id` | `UUID` | PK, `DEFAULT gen_random_uuid()` | Gerado pelo banco. |
| `name` | `TEXT` | `NOT NULL`, `CHECK (char_length(name) >= 3)` | Nome completo. |
| `email` | `CITEXT` | `NOT NULL`, `UNIQUE` | Único case-insensitive. |
| `password_hash` | `TEXT` | `NOT NULL` | bcrypt, custo ≥ 12. Nunca serializado. |
| `document` | `TEXT` | `NOT NULL`, `UNIQUE` | CPF, 11 dígitos, só números. |
| `role` | `TEXT` | `NOT NULL`, `CHECK (role IN ('master','admin','manager','client'))` | |
| `manager_id` | `UUID` | `NULL`, `REFERENCES users(id)` | Criador (manager+). `NULL` no registro público. |
| `active` | `BOOLEAN` | `NOT NULL`, `DEFAULT true` | Soft delete → `false`. |
| `created_at` | `TIMESTAMPTZ` | `NOT NULL`, `DEFAULT now()` | Gerado pelo banco. |
| `updated_at` | `TIMESTAMPTZ` | `NULL` | `NULL` na criação; setado na 1ª atualização e nas seguintes. |

**Índices:** `UNIQUE(email)`, `UNIQUE(document)`, `INDEX(manager_id)`,
`INDEX(role)`, `INDEX(active)`. Migrações **apenas aditivas** (AGENTS.md §5);
requer extensões `pgcrypto` (UUID) e `citext`.

## Regras de Negócio
- **RN01 — Hierarquia de criação** (`POST /v1/users`): cada papel só cria papéis abaixo dele.
  - `master` → cria `master`, `admin`, `manager`, `client`.
  - `admin` → cria `manager`, `client`.
  - `manager` → cria `client`.
  - `client` → **não cria ninguém** (`403`).
- **RN02 — Registro público** (`POST /v1/register`): sem autenticação; `role` é **forçada** a `manager` (qualquer `role` enviada no corpo é ignorada/rejeitada) e `manager_id = NULL`.
- **RN03 — Atribuição de `manager_id`**: em `POST /v1/users`, `manager_id` recebe o `id` do usuário autenticado criador. Imutável após criação (qualquer tentativa de alterar é ignorada/`422`).
- **RN04 — Escopo de visibilidade** (`GET /v1/users`):
  - `master`/`admin`: todos os usuários.
  - `manager`: apenas onde `manager_id = <seu id>` (filtro aplicado no repositório, `WHERE manager_id = $1`).
  - `client`: nenhum (`403`).
- **RN05 — Soft delete**: `DELETE` seta `active=false`; o registro **não** é removido fisicamente. Usuário inativo não faz login (RN09) nem pode ser referenciado em novas operações (ex.: como `manager_id`).
- **RN06 — Permissão de delete**: `master`/`admin` deletam qualquer usuário; `manager` só os que criou (`manager_id = seu id`); `client` não deleta (`403`).
- **RN07 — Acesso a detalhe/atualização**: `master`/`admin` acessam qualquer usuário; `manager`/`client` acessam **somente o próprio** registro (`id` == `user_id` do token).
- **RN08 — Role na atualização**: `PUT /v1/users/{id}` não permite que um usuário altere a própria `role`; alteração de `role` por `master`/`admin` deve respeitar RN01. `manager_id`, `password` e `active` **nunca** são alterados por este endpoint.
- **RN09 — Login bloqueado para inativo**: `active=false` ⇒ login retorna `401` com erro genérico (sem revelar o motivo).
- **RN10 — Troca de senha**: `POST /v1/users/{id}/change-password` exige `old_password` correta; a nova senha segue as validações de força (V-Password) e não pode ser igual à atual.
- **RN11 — `updated_at`**: `NULL`/zero na criação; preenchido com `now()` na primeira e nas demais atualizações (qualquer mutação persistida, incluindo soft delete e troca de senha).
- **RN12 — Unicidade**: `email` e `document` são únicos entre **todos** os registros (inclusive inativos); violação ⇒ `409`.

## Validações Técnicas
> Validação crítica (auth, CPF, controle de acesso) exige cobertura de testes **100%** (AGENTS.md §4).

- **`name`**: string, não vazio, `minLength = 3`, `maxLength = 255` (trim antes de validar).
- **`email`**: formato válido (`go-playground/validator` `email`), normalizado para lowercase/trim, único.
- **`document` (CPF)**: 11 dígitos (somente números após normalização), dígitos verificadores válidos (algoritmo de CPF), único. Rejeitar sequências triviais (`00000000000`, etc.).
- **`password`** (V-Password): `minLength = 8`, ao menos 1 letra maiúscula, 1 dígito e 1 caractere especial. **Nunca** retornada, logada ou comparada em texto plano — apenas hash bcrypt (custo ≥ 12).
- **`role`**: enum `{master, admin, manager, client}`; em `/v1/register` forçada a `manager`; em `/v1/users` validada contra RN01.
- **`manager_id`**: se presente (criação autenticada), deve referenciar usuário **ativo** existente; senão `422`. No registro público é sempre `NULL`.
- **`active`**: boolean; **não** alterável via create/update — apenas via `DELETE` (soft delete).
- **Paginação** (`GET /v1/users`): `limit` (1–100, default 20), `offset` (≥ 0, default 0); filtros opcionais `role`, `active`, `manager_id` (este último ignorado/forçado para `manager`).
- **Datas**: `created_at`/`updated_at` gerenciadas conforme RN11; nunca aceitas do cliente.

## Regras de Acesso (AuthZ)
| Endpoint | Método | Auth | Papéis permitidos / Escopo |
|----------|--------|------|----------------------------|
| `/v1/register` | `POST` | público | qualquer — cria `manager` |
| `/v1/auth/login` | `POST` | público | qualquer credencial válida e ativa |
| `/v1/auth/refresh` | `POST` | refresh token válido | titular do token |
| `/v1/users` | `POST` | JWT | conforme RN01 (`client` → `403`) |
| `/v1/users` | `GET` | JWT | `master`/`admin`: todos · `manager`: próprios · `client`: `403` |
| `/v1/users/{id}` | `GET` | JWT | `master`/`admin`: qualquer · `manager`/`client`: só o próprio |
| `/v1/users/{id}` | `PUT` | JWT | `master`/`admin`: qualquer · próprio usuário (campos limitados, sem `role`) |
| `/v1/users/{id}` | `DELETE` | JWT | `master`/`admin`: qualquer · `manager`: próprios criados · `client`: `403` |
| `/v1/users/{id}/change-password` | `POST` | JWT | `master`/`admin` · o próprio usuário |

> **Anti-enumeração (AGENTS.md §6)**: recurso inexistente **ou** sem permissão retorna a
> mesma resposta genérica (`404`), nunca revelando a existência do registro.

## Contratos de API
Erros sempre no formato JSON padronizado (`pkg/apperrors` / `pkg/httputil`, AGENTS.md §3):
`{ "error": { "code", "message", "details": [...], "request_id" } }`.

### `POST /v1/register` — registro público
- **Request** `201`:
  ```json
  { "name": "Ana Souza", "email": "ana@ex.com", "document": "39053344705", "password": "Str0ng@Pass" }
  ```
- **Response** `201` (`User`, sem senha):
  ```json
  {
    "id": "0f1c...-uuid", "name": "Ana Souza", "email": "ana@ex.com",
    "document": "39053344705", "role": "manager", "manager_id": null,
    "active": true, "created_at": "2026-06-13T12:00:00Z", "updated_at": null
  }
  ```
- **Erros**: `400` payload malformado · `409` email/document já existe · `422` validação · `429` rate limit.

### `POST /v1/auth/login`
- **Request**: `{ "email": "ana@ex.com", "password": "Str0ng@Pass" }`.
- **Response** `200` (`TokenPair`):
  ```json
  { "access_token": "<jwt>", "token_type": "Bearer", "expires_in": 43200, "refresh_token": "<opaque>" }
  ```
  > `refresh_token` pode ser entregue também via cookie `HttpOnly; Secure; SameSite=Strict`.
- **Erros**: `401` credencial inválida **ou** usuário inativo (mensagem genérica, RN09) · `400` · `429`.

### `POST /v1/auth/refresh`
- **Request**: `{ "refresh_token": "<opaque>" }` (ou cookie).
- **Response** `200`: novo `TokenPair` (refresh token **rotacionado**; o anterior é revogado).
- **Erros**: `401` refresh ausente/expirado/revogado · `429`.

### `POST /v1/users` — criação autenticada
- **Header**: `Authorization: Bearer <access_token>`.
- **Request**: igual a register + `"role": "client|manager|admin|master"` (validado por RN01).
- **Response** `201`: `User` com `manager_id` = id do criador.
- **Erros**: `401` · `403` (role acima do permitido / `client`) · `409` · `422` · `429`.

### `GET /v1/users` — listagem paginada
- **Query**: `?limit=20&offset=0&role=client&active=true&manager_id=<uuid>`.
- **Response** `200`:
  ```json
  {
    "data": [ { "id": "...", "name": "...", "role": "client", "active": true, "...": "..." } ],
    "pagination": { "limit": 20, "offset": 0, "total": 137 }
  }
  ```
  > Senha **nunca** presente. Para `manager`, `manager_id` é forçado ao próprio id.
- **Erros**: `401` · `403` (`client`).

### `GET /v1/users/{id}`
- **Response** `200`: `User`. **Erros**: `401` · `404` (inexistente **ou** sem permissão, RN anti-enumeração).

### `PUT /v1/users/{id}`
- **Request** (campos atualizáveis): `{ "name": "...", "email": "...", "document": "...", "role": "..." }`.
  `role` só por `master`/`admin` e sob RN01; `password`/`manager_id`/`active` rejeitados.
- **Response** `200`: `User` atualizado (`updated_at` preenchido). **Erros**: `401` · `403` · `404` · `409` · `422`.

### `DELETE /v1/users/{id}` — soft delete
- **Response** `204` (sem corpo); seta `active=false`, `updated_at=now()`.
- **Erros**: `401` · `403` (escopo, RN06) · `404`.

### `POST /v1/users/{id}/change-password`
- **Request**: `{ "old_password": "...", "new_password": "Nov0@Pass" }`.
- **Response** `204`. Invalida refresh tokens ativos do usuário (forçar novo login recomendado).
- **Erros**: `401` (token inválido **ou** `old_password` incorreta) · `403` · `404` · `422` (nova senha fraca / igual à atual).

## Fluxos de Autenticação
1. **Obtenção**: `login` valida credencial + `active=true` → emite `access_token` (JWT, claims `user_id`, `role`, `iat`, `exp`; TTL **12h**) e `refresh_token` (opaco, alta entropia; TTL **7 dias**) **persistido** em tabela `refresh_tokens` (hash do token, `user_id`, `expires_at`, `revoked_at`).
2. **Uso**: cada request protegida envia `Authorization: Bearer <access_token>`. O **middleware de autenticação** valida assinatura, `exp`/`iat` e injeta `user_id` e `role` no `context`. O **middleware de autorização** aplica RBAC + escopo (tabela AuthZ / RN01–RN07).
3. **Renovação**: `refresh` verifica o refresh token contra o banco (existe, não expirado, não revogado), **revoga o atual e emite um novo par** (rotação). Reuso de token revogado ⇒ `401` (e, opcionalmente, revogação em cascata da família).
4. **Revogação**: logout / troca de senha / soft delete revogam refresh tokens ativos do usuário.

## Considerações de Segurança (AGENTS.md §6)
- Senha **nunca** logada, retornada ou comparada em texto plano; `password_hash` com `json:"-"` e `LogValue` redigido.
- bcrypt custo ≥ 12; comparação em tempo constante.
- JWT assinado com segredo forte de env (`JWT_SECRET`); validar `exp`/`iat`; refresh **rotacionado e revogável** em banco.
- **Anti-enumeração**: login retorna erro genérico; detalhe/permissão negada retorna `404` uniforme.
- **Rate limiting** em `login`, `refresh` e `register`: ~5 req/min por IP (+ chave por email no login) → `429`.
- **SQL injection**: somente prepared statements/placeholders; nunca concatenar input.
- **Transações**: criação de usuário roda em transação (checagem de unicidade + validação de `manager_id` ativo + insert) garantindo consistência.
- TLS 1.2+ em produção; cookies de refresh `HttpOnly; Secure; SameSite=Strict`.
- `context` com timeout em toda I/O; sem vazamento de goroutine; graceful shutdown (AGENTS.md §8).

## Critérios de Aceitação
> Cada item mapeia para ≥1 cenário em `acceptance.feature`.

- [ ] `POST /v1/register` cria usuário `manager` com `manager_id=null` e responde `201` sem senha.
- [ ] `register` força `role=manager` mesmo se outra role for enviada.
- [ ] Email ou CPF duplicado retorna `409` (inclusive contra registros inativos).
- [ ] CPF com dígito verificador inválido retorna `422`.
- [ ] Senha fraca (curta / sem maiúscula / sem dígito / sem símbolo) retorna `422`.
- [ ] `login` válido retorna access (TTL 12h) + refresh token; senha nunca aparece na resposta.
- [ ] `login` de usuário inativo retorna `401` genérico.
- [ ] `refresh` emite novo par e revoga o anterior; reuso do antigo retorna `401`.
- [ ] `master` cria `admin`; `admin` cria `manager`/`client`; `manager` cria `client`.
- [ ] `manager` tentando criar `admin` recebe `403`; `client` criando qualquer usuário recebe `403`.
- [ ] `POST /v1/users` grava `manager_id` = id do criador autenticado.
- [ ] `GET /v1/users` como `manager` lista apenas usuários com `manager_id = seu id`.
- [ ] `GET /v1/users` como `client` recebe `403`; senha nunca presente; paginação aplicada.
- [ ] `GET /v1/users/{id}` de recurso inexistente/sem permissão retorna `404` uniforme.
- [ ] `PUT /v1/users/{id}` não altera `role` quando feito pelo próprio usuário; nunca altera `password`/`manager_id`/`active`.
- [ ] `DELETE /v1/users/{id}` seta `active=false` sem remover fisicamente; `manager` só deleta os que criou.
- [ ] Usuário inativado não consegue logar.
- [ ] `change-password` exige `old_password` correta e aplica V-Password à nova.
- [ ] `updated_at` é `null` na criação e preenchido após qualquer atualização.
- [ ] `login`/`refresh`/`register` aplicam rate limit (`429`) ao exceder o limite.

## Dependências / Riscos
- Depende da feature `01` (infra: config, pool Postgres, migrações, middlewares base, graceful shutdown).
- Stack adicional: `golang-jwt/jwt`, `golang.org/x/crypto/bcrypt`, `go-playground/validator`, rate limiter (ex.: `chi`/`ulule/limiter`), extensões PG `pgcrypto` + `citext`.
- Risco: vazamento de PII/credenciais → mitigado por redação em log, `json:"-"`, anti-enumeração e rate limit.
- Risco: roubo de refresh token → mitigado por rotação + revogação em banco e detecção de reuso.
- Retrocompat (AGENTS.md §5): primeira versão dos contratos `/v1`; evoluções futuras apenas aditivas.
