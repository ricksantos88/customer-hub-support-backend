# Feature: Autenticação e Gestão de Entidades

## Objetivo
Prover autenticação via JWT (access token + refresh token) e expor endpoints de CRUD para as entidades `Company` e `User` criadas na Feature 01, com controle de acesso baseado em roles. Todos os endpoints devem ser documentados com a lib [`swaggor`](https://github.com/ricksantos88/swaggor).

## Dependências e Ferramentas
- **Documentação de API**: [`github.com/ricksantos88/swaggor`](https://github.com/ricksantos88/swaggor) — anotações `@` em doc-comments dos handlers, Swagger UI em `/swaggor/`, spec JSON em `/swaggor/doc.json`.
- **Auth**: JWT HS256 via lib padrão Go (`golang-jwt/jwt`), refresh tokens em tabela `refresh_tokens` no PostgreSQL.
- **Middleware**: validação de token + extração de claims (`user_id`, `company_id`, `role`) em todo request autenticado.

## User Stories
- Como **usuário cadastrado**, quero fazer login com email e senha para receber um access token e um refresh token.
- Como **usuário autenticado**, quero renovar meu access token usando o refresh token, sem precisar logar novamente.
- Como **usuário autenticado**, quero fazer logout para invalidar meu refresh token.
- Como **master ou admin**, quero gerenciar (criar, listar, atualizar, desativar) empresas e usuários do sistema.
- Como **manager**, quero gerenciar usuários e dados da minha própria empresa apenas.
- Como **single_user**, quero visualizar apenas meus próprios dados (sem permissão de CRUD sobre outras entidades).

## Regras de Negócio — Autenticação

### Login
- Endpoint público: `POST /auth/login`.
- Recebe `email` e `password`.
- Valida credenciais contra o banco (bcrypt).
- Se `active = false`, retorna 403 ("Account disabled").
- Retorna:
  - `access_token`: JWT com validade de **15 minutos**, contendo claims: `user_id`, `company_id`, `role`, `exp`.
  - `refresh_token`: token opaco (UUID v4), armazenado em banco (tabela `refresh_tokens`) com validade de **7 dias**.

### Refresh Token
- Endpoint: `POST /auth/refresh`.
- Recebe `refresh_token` no body.
- Valida existência, validade e se não foi revogado (`revoked_at IS NULL`).
- Emite novo `access_token` (15 min) e **rotaciona** o refresh token (invalida o antigo, emite novo).
- Se refresh token expirado ou revogado → 401.

### Logout
- Endpoint autenticado: `POST /auth/logout`.
- Requer `Authorization: Bearer <access_token>`.
- Revoga o refresh token ativo do usuário (`revoked_at = NOW()`).
- Retorna 204.

### Segurança JWT
- Algoritmo: **HS256** (secret via env `JWT_SECRET`).
- Claims obrigatórias: `user_id` (UUID), `company_id` (UUID), `role` (string), `iat`, `exp`.
- Middleware valida assinatura, expiração e presença de claims em toda rota protegida.

---

## Regras de Negócio — CRUD de Entidades

### Matriz de Permissões

| Operação              | master | admin | manager         | single_user |
|-----------------------|--------|-------|-----------------|-------------|
| Listar empresas       | todas  | sua matriz + filiais | sua empresa apenas | ✗ |
| Ver empresa           | ✓      | só da sua hierarquia | só a própria | ✗ |
| Criar empresa         | ✓      | só filial da sua matriz | ✗ | ✗ |
| Atualizar empresa     | ✓      | só da sua hierarquia | ✗ | ✗ |
| Desativar empresa     | ✓      | ✗ | ✗ | ✗ |
| Listar usuários       | todos  | só da sua empresa | só da sua empresa | ✗ |
| Ver usuário           | ✓      | só da sua empresa | só da sua empresa | só o próprio |
| Criar usuário         | ✓      | manager/single_user da sua empresa | ✗ | ✗ |
| Atualizar usuário     | ✓      | só da sua empresa (não pode alterar role para admin/master) | só o próprio perfil | só o próprio perfil |
| Desativar usuário     | ✓      | só da sua empresa | ✗ | ✗ |

### Regras específicas
- **manager**: só acessa recursos vinculados ao seu `company_id`. Não pode criar, desativar nem alterar roles.
- **admin**: não pode criar matriz, não pode criar/promover roles `admin` ou `master`.
- **master**: acesso irrestrito.
- Soft delete: desativar = `active = false`. Registro permanece no banco.
- Usuário/empresa inativo não aparece em listagens para roles não-master.

---

## Endpoints

### Auth
| Método | Rota            | Auth     | Descrição                      |
|--------|-----------------|----------|--------------------------------|
| POST   | /auth/login     | público  | Login com email + senha        |
| POST   | /auth/refresh   | público  | Renova access token            |
| POST   | /auth/logout    | Bearer   | Revoga refresh token           |

### Companies
| Método | Rota                | Auth   | Roles permitidas          |
|--------|---------------------|--------|---------------------------|
| GET    | /companies          | Bearer | master, admin             |
| GET    | /companies/:id      | Bearer | master, admin, manager    |
| POST   | /companies          | Bearer | master, admin             |
| PUT    | /companies/:id      | Bearer | master, admin             |
| PATCH  | /companies/:id      | Bearer | master, admin             |
| DELETE | /companies/:id      | Bearer | master                    |

### Users
| Método | Rota            | Auth   | Roles permitidas                      |
|--------|-----------------|--------|---------------------------------------|
| GET    | /users          | Bearer | master, admin, manager                |
| GET    | /users/:id      | Bearer | master, admin, manager, single_user*  |
| POST   | /users          | Bearer | master, admin                         |
| PUT    | /users/:id      | Bearer | master, admin, manager*, single_user* |
| PATCH  | /users/:id      | Bearer | master, admin, manager*, single_user* |
| DELETE | /users/:id      | Bearer | master, admin                         |

> `*` restrição: só o próprio recurso ou da própria empresa.

---

## Payload de Company (POST/PUT/PATCH)

```json
{
  "type": "filial",
  "parent_company_id": "uuid (obrigatório se filial)",
  "cnpj": "14 dígitos",
  "razao_social": "string",
  "nome_fantasia": "string (opcional)",
  "inscricao_estadual": "string (opcional)",
  "inscricao_municipal": "string (opcional)",
  "email_contato": "string",
  "telefone": "string (opcional)",
  "endereco": {
    "logradouro": "string",
    "numero": "string",
    "complemento": "string (opcional)",
    "bairro": "string",
    "cidade": "string",
    "estado": "string (2 letras, ex: SP)",
    "cep": "string (8 dígitos)"
  }
}
```

> O objeto `endereco` é **obrigatório** em criação. Todos os campos marcados sem "opcional" são obrigatórios.

---

## Validações Técnicas
- `email` + `password` obrigatórios no login (422 se ausentes).
- `refresh_token` obrigatório no refresh (422 se ausente).
- JWT expirado → 401 com mensagem `"token expired"`.
- JWT inválido → 401 com mensagem `"invalid token"`.
- Acesso a recurso sem permissão → 403.
- Recurso não encontrado → 404.
- Paginação em listagens: query params `page` (default 1) e `limit` (default 20, max 100).
- Filtros em listagens: `active` (bool), `company_id` (UUID) — disponíveis conforme role.

## Documentação de API (swaggor)
- Todo handler deve ter anotações `swaggor` no doc-comment.
- Usar `@Auth bearer` em todos os endpoints protegidos.
- Montar Swagger UI em `/swaggor/` e spec JSON em `/swaggor/doc.json`.
- Exemplo obrigatório de anotação:

```go
// Login authenticates a user and returns JWT tokens.
//
// @Route    POST /auth/login
// @Summary  User Login
// @Desc     Validates credentials and returns access_token + refresh_token.
// @Tags     auth
// @Body     LoginRequest
// @Response 200 LoginResponse  "Authenticated"
// @Response 401 ErrorResponse  "Invalid credentials"
// @Response 403 ErrorResponse  "Account disabled"
// @Response 422 ErrorResponse  "Validation error"
func Login(w http.ResponseWriter, r *http.Request) { ... }
```

## Critérios de Aceitação
- [ ] Login com credenciais válidas retorna `access_token` (exp 15min) e `refresh_token` (exp 7d).
- [ ] Login com senha errada retorna 401.
- [ ] Login com usuário inativo retorna 403.
- [ ] Refresh com token válido emite novo par e revoga o anterior.
- [ ] Refresh com token expirado retorna 401.
- [ ] Logout revoga refresh token e retorna 204.
- [ ] Rota protegida sem token retorna 401.
- [ ] Rota protegida com token expirado retorna 401.
- [ ] master acessa CRUD completo de companies e users.
- [ ] admin não cria matriz nem usuário admin/master.
- [ ] manager só acessa recursos da própria empresa; não cria nem deleta.
- [ ] single_user só acessa e atualiza o próprio perfil.
- [ ] Listagens respeitam paginação (`page`, `limit`).
- [ ] Entidades inativas não aparecem em listagens para non-master.
- [ ] Todos os endpoints possuem anotações swaggor e aparecem no Swagger UI.
