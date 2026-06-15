# Feature: Empresas e Filiais (Cadastro, Hierarquia e Vínculos)

> Status: `draft`
> Autor: time backend  ·  Data: 2026-06-14
> Arquivo canônico desta spec (SDD, `specs/README.md`). Equivale ao solicitado `SPEC_3_EMPRESAS_E_FILIAIS.md`.

## 1. Visão Geral
Entregar o módulo de gestão de **empresas (matrizes)** e **filiais** com cadastro completo
para o mercado brasileiro (dados cadastrais, fiscais e endereço), CRUD versionado,
soft delete em cascata e o modelo de **vínculos N:N** entre empresas/filiais e usuários
(`user_companies`) e clientes (`client_companies`). É a terceira feature de negócio,
construída sobre a infraestrutura (feature `01`) e o módulo de identidade/roles
(feature `02`). Habilita o contexto de negócio que as features operacionais futuras
(ex.: atendimento, chamados) consumirão.

> **Princípios herdados do `AGENTS.md`** (refletidos na implementação futura, não nesta spec):
> TDD Red→Green→Refactor (§4), retrocompatibilidade aditiva de contratos e migrações (§5),
> segurança em cada linha (§6), observabilidade com `log/slog` + OpenAPI gerada por
> `swaggo/swag` (§7), `context` com timeout, graceful shutdown e injeção de dependência (§8–9).

## User Stories
- Como **admin/master**, quero cadastrar empresas com todos os dados cadastrais/fiscais para refletir a realidade jurídica do cliente.
- Como **manager**, quero gerenciar apenas as empresas/filiais às quais estou vinculado.
- Como **admin/master/manager**, quero criar filiais sob uma matriz e vincular usuários responsáveis.
- Como **operador**, quero soft delete que desative a matriz e suas filiais em cascata, preservando histórico.
- Como **client**, quero consultar apenas as empresas às quais fui vinculado.

## Escopo
**Inclui:**
- Entidades `Company` (matriz) e `Branch` (filial) com endereço completo e dados de mercado BR.
- Tabelas de vínculo N:N: `user_companies` e `client_companies`.
- CRUD `/v1/companies` e `/v1/branches` com paginação, filtros e ordenação.
- Gestão de vínculos de usuários: `/v1/companies/{id}/users` (+ análogo para filiais).
- Consulta das empresas de um cliente: `/v1/clients/{client_id}/companies`.
- Soft delete com cascata matriz → filiais; unicidade de CNPJ entre registros ativos.
- Escopo de visibilidade por papel (RBAC + vínculo).

**Não inclui:** criação do `client` em si e a obrigatoriedade do vínculo no ato da criação
do cliente (pertence à spec do módulo Cliente — aqui apenas a tabela `client_companies` é
definida); integrações externas (consulta automática de CNPJ na Receita), faturamento,
e entidades operacionais de negócio. Ficam para features seguintes.

## 2. Modelo de Dados
Contratos formais em `data/_models/`. Resumo:

| Entidade | Schema | Descrição |
|----------|--------|-----------|
| `Company` | `data/_models/company.schema.json` | Empresa matriz com dados cadastrais/fiscais e endereço. |
| `Branch` | `data/_models/branch.schema.json` | Filial vinculada obrigatoriamente a uma matriz. |
| `UserCompanyLink` | `data/_models/user_company_link.schema.json` | Vínculo N:N usuário (master/admin/manager) ↔ empresa/filial. |
| `ClientCompanyLink` | `data/_models/client_company_link.schema.json` | Vínculo N:N client ↔ empresa/filial. |
| `Address` | `data/_models/address.schema.json` | Value object de endereço (embutido em company/branch). |

### 2.1 Tabela `companies`
> Campos de mercado BR. `Obrig.` = obrigatório na criação. Onde "Receita" aparece, o valor
> deriva de dados públicos do CNPJ (preenchimento manual nesta feature; integração futura).

| Campo | Tipo | Obrig. | Descrição / Regra |
|-------|------|:------:|-------------------|
| `id` | `UUID` | auto | PK, `DEFAULT gen_random_uuid()`. |
| `legal_name` | `TEXT` | sim | Razão social. `minLength 3`. |
| `trade_name` | `TEXT` | não | Nome fantasia. |
| `cnpj` | `CHAR(14)` | sim | 14 dígitos, dígitos verificadores válidos, único entre ativos (RN-Unicidade). |
| `state_registration` | `TEXT` | não | Inscrição estadual (ou `ISENTO`). |
| `municipal_registration` | `TEXT` | não | Inscrição municipal. |
| `nire` | `TEXT` | não | Número de Identificação do Registro de Empresas (Junta Comercial). |
| `foundation_date` | `DATE` | não | Data de fundação/abertura. Não pode ser futura. |
| `tax_regime` | `TEXT` | sim | Enum: `simples_nacional`, `lucro_presumido`, `lucro_real`, `mei`. |
| `legal_nature` | `TEXT` | não | Natureza jurídica (código + descrição, ex.: `206-2 Sociedade Empresária Limitada`). |
| `company_size` | `TEXT` | não | Porte: `mei`, `me`, `epp`, `demais`. |
| `primary_cnae` | `CHAR(7)` | sim | CNAE principal (7 dígitos). |
| `secondary_cnaes` | `TEXT[]` | não | CNAEs secundários (lista de 7 dígitos). |
| `share_capital` | `NUMERIC(15,2)` | não | Capital social (BRL), ≥ 0. |
| `registration_status` | `TEXT` | sim | Situação cadastral: `ativa`, `suspensa`, `inapta`, `baixada`, `nula`. Default `ativa`. |
| `phone` | `TEXT` | não | E.164 ou nacional com DDD. |
| `email` | `CITEXT` | não | Formato válido. |
| `address` | `JSONB`/colunas | sim | Endereço completo (ver 2.5). Obrigatório. |
| `active` | `BOOLEAN` | auto | Soft delete → `false`. Default `true`. |
| `created_by` | `UUID` | auto | Usuário criador (FK `users.id`). |
| `created_at` | `TIMESTAMPTZ` | auto | `DEFAULT now()`. |
| `updated_at` | `TIMESTAMPTZ` | auto | `NULL` na criação; `now()` nas atualizações. |

**Índices:** `UNIQUE(cnpj) WHERE active` (parcial), `INDEX(registration_status)`,
`INDEX(tax_regime)`, `INDEX(active)`, `INDEX((address->>'city'))`.

### 2.2 Tabela `branches`
Mesmos campos cadastrais/fiscais e endereço de `companies` (filial possui CNPJ próprio,
ordem `0002+`), **mais** o vínculo obrigatório com a matriz:

| Campo | Tipo | Obrig. | Descrição / Regra |
|-------|------|:------:|-------------------|
| `id` | `UUID` | auto | PK. |
| `company_id` | `UUID` | **sim** | FK `companies.id` — matriz à qual pertence. **Imutável** após criação. |
| `legal_name` | `TEXT` | sim | Razão social da filial. |
| `trade_name` | `TEXT` | não | |
| `cnpj` | `CHAR(14)` | sim | Único entre ativos (compartilha a regra com `companies`). |
| `state_registration` … `email` | — | — | Idem `companies` (2.1). |
| `address` | `JSONB`/colunas | sim | Endereço completo obrigatório. |
| `active` | `BOOLEAN` | auto | Desativada em cascata quando a matriz é desativada (RN-Cascata). |
| `created_by` | `UUID` | auto | FK `users.id`. |
| `created_at` / `updated_at` | `TIMESTAMPTZ` | auto | Idem `companies`. |

**Índices:** `INDEX(company_id)`, `UNIQUE(cnpj) WHERE active`, `INDEX(active)`.

### 2.3 Tabela `user_companies`
Vínculo N:N entre usuários **master/admin/manager** e empresas/filiais.

| Campo | Tipo | Obrig. | Descrição / Regra |
|-------|------|:------:|-------------------|
| `id` | `UUID` | auto | PK. |
| `user_id` | `UUID` | sim | FK `users.id`. Usuário deve ter role ∈ {master, admin, manager} e estar ativo. |
| `company_id` | `UUID` | cond. | FK `companies.id`. Obrigatório se `branch_id` nulo. |
| `branch_id` | `UUID` | cond. | FK `branches.id`. Mutuamente exclusivo/complementar a `company_id`. |
| `created_at` | `TIMESTAMPTZ` | auto | `DEFAULT now()`. |

**Constraints:** `CHECK (company_id IS NOT NULL OR branch_id IS NOT NULL)`;
`UNIQUE(user_id, company_id, branch_id)`. Pelo menos um alvo (empresa ou filial).

### 2.4 Tabela `client_companies`
Vínculo N:N entre usuários **role `client`** e empresas/filiais. Estrutura espelha
`user_companies`, trocando a restrição de role para `client`. **Obrigatório no momento da
criação do cliente** (regra a ser aplicada na spec do módulo Cliente; aqui só a tabela).

| Campo | Tipo | Obrig. | Descrição / Regra |
|-------|------|:------:|-------------------|
| `id` | `UUID` | auto | PK. |
| `client_id` | `UUID` | sim | FK `users.id` com role `client` ativo. |
| `company_id` | `UUID` | cond. | FK `companies.id`. Obrigatório se `branch_id` nulo. |
| `branch_id` | `UUID` | cond. | FK `branches.id`. |
| `created_at` | `TIMESTAMPTZ` | auto | `DEFAULT now()`. |

**Constraints:** `CHECK (company_id IS NOT NULL OR branch_id IS NOT NULL)`;
`UNIQUE(client_id, company_id, branch_id)`.

### 2.5 Value Object `Address` (embutido)
Obrigatório em empresas e filiais. Campos: `zip_code` (CEP, 8 dígitos), `street`
(logradouro), `number`, `complement` (opcional), `district` (bairro), `city`, `state`
(UF, 2 letras), `country` (default `BR`). Todos obrigatórios exceto `complement`.

## 3. Contratos dos Endpoints
Versionamento `/v1`. `Authorization: Bearer <access_token>` em todos exceto onde indicado.
Erros no formato padronizado (`pkg/apperrors`/`pkg/httputil`, AGENTS.md §3):
`{ "error": { "code", "message", "details": [...], "request_id" } }`.

### 3.1 Empresas — `/v1/companies`

| Método | Caminho | Permissão mínima | Descrição |
|--------|---------|------------------|-----------|
| POST | `/v1/companies` | master, admin, manager | Cria matriz; vincula o criador automaticamente. |
| GET | `/v1/companies` | master, admin, manager | Lista (paginação/filtros/ordenação); escopo por vínculo p/ manager. |
| GET | `/v1/companies/{id}` | master, admin, manager (vinculado) | Detalhe. |
| PUT | `/v1/companies/{id}` | master, admin, manager (vinculado) | Atualiza dados. |
| DELETE | `/v1/companies/{id}` | master, admin, manager (vinculado) | Soft delete + cascata para filiais. |

**`POST /v1/companies` — request:**
```json
{
  "legal_name": "Acme Indústria LTDA",
  "trade_name": "Acme",
  "cnpj": "12345678000195",
  "state_registration": "ISENTO",
  "tax_regime": "lucro_presumido",
  "primary_cnae": "2599301",
  "secondary_cnaes": ["4669999"],
  "share_capital": 150000.00,
  "company_size": "epp",
  "foundation_date": "2015-03-10",
  "phone": "+5511999990000",
  "email": "contato@acme.com",
  "address": {
    "zip_code": "01310930", "street": "Av. Paulista", "number": "1000",
    "complement": "Sala 12", "district": "Bela Vista", "city": "São Paulo",
    "state": "SP", "country": "BR"
  }
}
```
**Response `201`** (`Company`): inclui `id`, `registration_status: "ativa"`, `active: true`,
`created_by`, `created_at`, `updated_at: null`, e vínculo do criador já criado em `user_companies`.
**Erros:** `400` malformado · `401` · `403` (role/escopo) · `409` CNPJ duplicado · `422` validação.

**`GET /v1/companies` — query:** `?limit=20&offset=0&active=true&city=São Paulo&tax_regime=lucro_real&registration_status=ativa&sort=legal_name:asc`.
**Response `200`:**
```json
{
  "data": [ { "id": "...", "legal_name": "...", "cnpj": "...", "active": true, "...": "..." } ],
  "pagination": { "limit": 20, "offset": 0, "total": 42 }
}
```
> Para `manager`, retorna apenas empresas às quais está vinculado (`WHERE id IN (SELECT company_id FROM user_companies WHERE user_id = $1)`).

**`DELETE /v1/companies/{id}` → `204`**: seta `active=false` na matriz e em todas as filiais
(`UPDATE branches SET active=false WHERE company_id=$1`), em **transação**.

### 3.2 Filiais — `/v1/branches`

| Método | Caminho | Permissão mínima | Descrição |
|--------|---------|------------------|-----------|
| POST | `/v1/branches` | master, admin, manager (vinculado à matriz) | Cria filial sob uma matriz. |
| GET | `/v1/branches` | master, admin, manager | Lista; filtro `company_id`; escopo p/ manager. |
| GET | `/v1/branches/{id}` | master, admin, manager (vinculado) | Detalhe. |
| PUT | `/v1/branches/{id}` | master, admin, manager (vinculado) | Atualiza (`company_id` imutável). |
| DELETE | `/v1/branches/{id}` | master, admin, manager (vinculado) | Soft delete da filial. |

**`POST /v1/branches` — request:** igual a company + `"company_id": "<uuid-matriz>"`.
A matriz deve existir, estar **ativa** e o criador deve estar vinculado a ela (manager).
O criador é vinculado automaticamente à filial em `user_companies`.
**Response `201`** (`Branch`). **Erros:** `401` · `403` · `404` (matriz inexistente/sem acesso) · `409` · `422`.

### 3.3 Vínculos de usuários — `/v1/companies/{id}/users`

| Método | Caminho | Permissão mínima | Descrição |
|--------|---------|------------------|-----------|
| GET | `/v1/companies/{id}/users` | master, admin, manager (vinculado) | Lista usuários vinculados. |
| POST | `/v1/companies/{id}/users` | master, admin, manager (vinculado) | Vincula usuário(s) (master/admin/manager). |
| DELETE | `/v1/companies/{id}/users/{user_id}` | master, admin, manager (vinculado) | Desvincula usuário. |

**`POST` — request:** `{ "user_ids": ["<uuid>", "<uuid>"] }`.
Regras: cada `user_id` deve existir, estar ativo e ter role ∈ {master, admin, manager} (RN-VínculoRole).
**Response `201`/`200`:** lista de vínculos resultante. **Erros:** `403` · `404` · `409` (vínculo já existe) · `422`.
> Endpoint análogo para filiais: `/v1/branches/{id}/users`.

### 3.4 Empresas de um cliente — `/v1/clients/{client_id}/companies`

| Método | Caminho | Permissão mínima | Descrição |
|--------|---------|------------------|-----------|
| GET | `/v1/clients/{client_id}/companies` | master, admin, manager (vinculado), **o próprio client** | Lista empresas/filiais vinculadas ao cliente. |

- O **próprio client** só pode consultar `client_id == seu user_id`; caso contrário `404` (anti-enumeração).
- `manager` só vê o resultado restrito às empresas às quais ele também está vinculado.
**Response `200`:** mesma envelope paginada de `GET /v1/companies`, derivada de `client_companies`.

## 4. Hierarquia e Regras de Negócio

### 4.1 Matriz de permissões
| Ação | master | admin | manager | client |
|------|:------:|:-----:|:-------:|:------:|
| Criar empresa/filial | ✅ | ✅ | ✅ (vira vinculado) | ❌ |
| Ler empresa/filial | ✅ todas | ✅ todas | ✅ só vinculadas | ✅ só vinculadas (consulta) |
| Atualizar empresa/filial | ✅ todas | ✅ todas | ✅ só vinculadas | ❌ |
| Soft delete | ✅ todas | ✅ todas | ✅ só vinculadas | ❌ |
| Gerenciar vínculos de usuários | ✅ | ✅ | ✅ dentro das vinculadas | ❌ |
| Gerenciar vínculos de clientes | ✅ | ✅ | ✅ dentro das vinculadas | ❌ |

### 4.2 Regras de negócio
- **RN01 — Vínculo obrigatório na criação**: toda empresa e filial nasce vinculada a **≥1 usuário** master/admin/manager; o **criador é vinculado automaticamente** (`user_companies`).
- **RN02 — Escopo do manager**: `manager` só lê/atualiza/deleta/cria-filial em empresas às quais está vinculado (`user_companies`). Fora do escopo ⇒ `404` (anti-enumeração).
- **RN03 — Filial exige matriz**: `branches.company_id` obrigatório, referência válida e matriz **ativa** no momento da criação. Imutável após criação.
- **RN04 — Cascata de soft delete**: desativar matriz (`active=false`) desativa todas as filiais em cascata, na mesma transação. Não há remoção física.
- **RN05 — Unicidade de CNPJ**: CNPJ único entre **empresas e filiais ativas** (índices parciais `WHERE active`). Reativação que colida com CNPJ ativo ⇒ `409`.
- **RN06 — Role no vínculo de usuário**: `user_companies` aceita apenas usuários com role ∈ {master, admin, manager} ativos. `client` em `user_companies` ⇒ `422`.
- **RN07 — Vínculo de cliente**: `client_companies` aceita apenas usuários role `client` ativos. Obrigatório na criação do cliente (módulo Cliente). Consulta de empresas do cliente deriva desta tabela.
- **RN08 — `created_by` e `updated_at`**: `created_by` = id do criador autenticado, imutável; `updated_at` `null` na criação, `now()` nas atualizações (inclui soft delete e cascata).
- **RN09 — Imutabilidade**: `cnpj` alterável apenas por master/admin (não por manager); `company_id` de filial e `created_by` nunca alteráveis via update.
- **RN10 — Endereço obrigatório**: empresa e filial exigem `address` completo válido (RN-Endereço, ver §5).

## 5. Validações e Segurança

### 5.1 Validações por campo
- `legal_name`: não vazio, `minLength 3`, `maxLength 255` (trim).
- `cnpj`: 14 dígitos (somente números após normalização), dígitos verificadores válidos, único entre ativos. Rejeitar sequências triviais.
- `tax_regime`: enum `{simples_nacional, lucro_presumido, lucro_real, mei}`.
- `registration_status`: enum `{ativa, suspensa, inapta, baixada, nula}` (default `ativa`).
- `company_size`: enum `{mei, me, epp, demais}`.
- `primary_cnae`: 7 dígitos; `secondary_cnaes`: lista de 7 dígitos.
- `share_capital`: numérico ≥ 0, 2 casas decimais.
- `foundation_date`: data válida, não futura.
- `email`: formato válido; `phone`: E.164 ou nacional com DDD.
- `address`: `zip_code` 8 dígitos; `state` UF de 2 letras válida; `street`/`number`/`district`/`city`/`country` não vazios; `complement` opcional.
- Paginação: `limit` 1–100 (default 20), `offset` ≥ 0; `sort` em campos permitidos (`legal_name`, `created_at`, `city`); filtros `active`, `city`, `tax_regime`, `registration_status`, `company_id`.
- `company_id` (filial) e `user_ids`/`client_id` (vínculos): referências existentes, ativas e com role compatível.

### 5.2 Segurança (AGENTS.md §6)
- **SQL injection**: somente prepared statements/placeholders; filtros e `sort` validados contra allow-list (nunca interpolar nome de coluna do cliente).
- **Anti-enumeração**: recurso fora do escopo do papel retorna `404` uniforme.
- **Transações**: criação de empresa (insert + vínculo do criador), criação de filial (validação de matriz + insert + vínculo) e soft delete em cascata rodam em transação para consistência.
- **AuthZ**: middleware valida JWT (feature 02) e aplica RBAC + verificação de vínculo (`user_companies`) por recurso.
- **PII / dados sensíveis**: sem segredos em log; `request_id`/`trace_id` em todo log estruturado (`log/slog` JSON).
- **Rate limiting e timeouts**: aplicados na camada HTTP e nas queries; `context` com deadline propagado.
- **Retrocompat (AGENTS.md §5)**: contratos `/v1` aditivos; migrações apenas aditivas; cascata documentada para evitar surpresa em clientes.
- **OpenAPI/Swagger**: documentação gerada automaticamente via `swaggo/swag` a partir das anotações dos handlers (cada endpoint com `@Summary/@Tags/@Param/@Success/@Failure/@Security`).

## 6. Critérios de Aceitação
> Cada item mapeia para ≥1 cenário em `acceptance.feature`.

- [ ] `POST /v1/companies` cria matriz, retorna `201` e vincula o criador em `user_companies`.
- [ ] CNPJ inválido (dígito verificador) retorna `422`; CNPJ duplicado entre ativos retorna `409`.
- [ ] Endereço incompleto/ inválido retorna `422`.
- [ ] `tax_regime`/`registration_status`/`company_size`/`cnae` fora do enum/formato retornam `422`.
- [ ] `POST /v1/branches` exige `company_id` de matriz ativa e à qual o criador (manager) está vinculado; senão `404`/`403`.
- [ ] `company_id` da filial e `created_by` não podem ser alterados via `PUT`.
- [ ] `manager` lê/atualiza/deleta apenas empresas/filiais vinculadas; fora do escopo retorna `404`.
- [ ] `client` não cria/atualiza/deleta empresas (`403`) e só consulta as vinculadas.
- [ ] `DELETE /v1/companies/{id}` seta `active=false` na matriz e em todas as filiais (cascata), sem remover fisicamente.
- [ ] `POST /v1/companies/{id}/users` vincula apenas usuários master/admin/manager ativos; `client` retorna `422`; vínculo duplicado retorna `409`.
- [ ] `DELETE /v1/companies/{id}/users/{user_id}` remove o vínculo.
- [ ] `GET /v1/clients/{client_id}/companies` lista as empresas vinculadas ao cliente; o próprio client só acessa o próprio `client_id`.
- [ ] Listagens aplicam paginação, filtros (status, cidade, regime) e ordenação por allow-list.
- [ ] `updated_at` é `null` na criação e preenchido após qualquer atualização (inclusive cascata).
- [ ] Erros seguem o formato JSON padronizado (`code`, `message`, `details`, `request_id`).
- [ ] Acesso sem token retorna `401`; papel sem permissão retorna `403` (ou `404` anti-enumeração quando aplicável).

## 7. Referências (campos de mercado BR)
- **Cadastro Nacional da Pessoa Jurídica (CNPJ)** — estrutura de 14 dígitos e dígitos verificadores (Receita Federal).
- **CNAE** — Classificação Nacional de Atividades Econômicas (IBGE/CONCLA), código de 7 dígitos.
- **Regimes tributários** — Simples Nacional, Lucro Presumido, Lucro Real, MEI (legislação tributária federal).
- **Porte da empresa** — MEI, ME, EPP, Demais (LC 123/2006).
- **NIRE** — Número de Identificação do Registro de Empresas (Juntas Comerciais).
- **Natureza jurídica** — tabela de naturezas jurídicas (CONCLA/Receita).
- **Situação cadastral** — ativa, suspensa, inapta, baixada, nula (Receita Federal).
- **Endereço/CEP** — Diretório Nacional de Endereços (Correios).

## Dependências / Riscos
- Depende da feature `01` (infra) e `02` (usuários/roles/JWT/middlewares de authN/authZ).
- Stack adicional: validador de CNPJ/CNAE/CEP, `go-playground/validator`, índices parciais Postgres.
- Risco: cascata de soft delete afetando filiais inadvertidamente → mitigado por transação, `updated_at` e testes de regressão.
- Risco: vazamento de escopo (manager vendo empresa não vinculada) → mitigado por filtro no repositório + anti-enumeração + testes 100% no controle de acesso (AGENTS.md §4).