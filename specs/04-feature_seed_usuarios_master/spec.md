# Feature: Seed de Usuários Master (Bootstrap de Administradores)

> Status: `draft`
> Autor: time backend  ·  Data: 2026-06-14

## Objetivo
Provisionar, via **migração idempotente e apenas aditiva**, os usuários `master`
iniciais que administram o sistema (`wendel@gwtech.com` e `gedalias@gwtech.com`).
É o **bootstrap do RBAC** da feature `02`: sem ao menos um `master` semeado não há
como criar `admin`/`manager`/`client` nem efetuar o primeiro login administrativo.
A semente roda no mesmo fluxo de migrações (`make migrate-up`), garantindo que todo
ambiente (local, staging, produção) nasça com os donos do sistema já existentes.

## User Stories
- Como **operador de plataforma**, quero que os `master` iniciais sejam criados automaticamente na migração para administrar o sistema desde o primeiro deploy, sem passo manual.
- Como **responsável de segurança**, quero que as senhas dos `master` **não** sejam versionadas em texto plano e que a rotação seja forçada, para não expor credenciais no repositório.
- Como **operador**, quero que re-rodar as migrações seja seguro (idempotente), para não duplicar nem sobrescrever os masters existentes.

## Escopo
**Inclui:**
- Migração de seed (`migrations/0000NN_seed_master_users.up.sql` / `.down.sql`) **apenas aditiva**.
- Inserção de **exatamente 2** usuários `role=master`, `manager_id=NULL`, `active=true`:
  `wendel@gwtech.com` e `gedalias@gwtech.com`.
- `password_hash` **bcrypt (custo ≥ 12)** — origem do hash via variável de ambiente no momento da migração (`psql -v`), nunca em texto plano no SQL versionado.
- Idempotência via `ON CONFLICT (email) DO NOTHING`.
- Massa de seed (atributos não sensíveis) em `data/masters.json`.

**Não inclui:** criação de `admin`/`manager`/`client`; endpoint HTTP de seed; UI;
rotação automática de senha; verificação de e-mail; MFA. A autenticação desses
masters reusa integralmente o `POST /v1/auth/login` da feature `02`.

## Modelos de Dados
Contratos formais em `data/_models/`. Resumo:

| Entidade | Schema | Descrição |
|----------|--------|-----------|
| `SeedMasterUser` | `data/_models/seed_master_user.schema.json` | Atributos **não sensíveis** de um usuário master semeado. O segredo (senha) nunca aparece aqui. |

> Reusa a tabela `users` da feature `02` (sem alteração de schema). Esta feature
> apenas **insere dados**; não cria nem altera colunas (AGENTS.md §5).

### Campos semeados em `users`
| Coluna | Valor na semente | Origem |
|--------|------------------|--------|
| `id` | `gen_random_uuid()` | banco |
| `name` | `Wendel` / `Gedalias` | `data/masters.json` |
| `email` | `wendel@gwtech.com` / `gedalias@gwtech.com` | `data/masters.json` (CITEXT, único) |
| `password_hash` | bcrypt custo ≥ 12 | **variável de ambiente** injetada na migração (`:wendel_hash`, `:gedalias_hash`) |
| `document` | CPF válido e único | `data/masters.json` |
| `role` | `master` | fixo |
| `manager_id` | `NULL` | fixo |
| `active` | `true` | fixo |
| `created_at` | `now()` | banco |
| `updated_at` | `NULL` | banco |

## Regras de Negócio
- **RN01 — Conjunto fixo**: a semente cria **exatamente** os dois masters `wendel@gwtech.com` e `gedalias@gwtech.com`. Nenhum outro usuário é tocado.
- **RN02 — Atributos do master**: todo registro semeado tem `role='master'`, `manager_id=NULL` e `active=true`.
- **RN03 — Idempotência**: re-executar a migração **não duplica** nem sobrescreve. Conflito de `email` ⇒ `ON CONFLICT (email) DO NOTHING` (re-run é no-op).
- **RN04 — Segredo fora do versionamento**: `password_hash` **nunca** é texto plano nem hash fixo commitado. O hash bcrypt vem de variável de ambiente no momento da migração (ex.: `MASTER_WENDEL_PASSWORD_HASH`, `MASTER_GEDALIAS_PASSWORD_HASH`). Ausência das variáveis ⇒ a migração **falha** (fail-fast), nunca semeia senha previsível (AGENTS.md §6).
- **RN05 — Unicidade de e-mail**: `email` é único case-insensitive (`CITEXT`). Já existir o e-mail ⇒ não cria (RN03).
- **RN06 — Documento válido**: `document` é CPF de 11 dígitos com dígitos verificadores válidos e único (regra herdada da feature `02`).
- **RN07 — Apenas aditiva**: migração somente insere; o `down` remove **somente** os dois seeds por e-mail (reversibilidade de dev). Em produção, `down` é desencorajado e nunca deve apagar dados de produção (AGENTS.md §5, RN07 da feature `01`).
- **RN08 — Auditoria**: `created_at = now()`, `updated_at = NULL` na semente (consistente com RN11 da feature `02`).

## Validações Técnicas
- `email`: formato válido, domínio `gwtech.com`, normalizado para lowercase, único (`CITEXT`).
- `name`: string, `minLength = 3`, `maxLength = 255`.
- `document` (CPF): 11 dígitos, dígitos verificadores válidos, único; rejeita sequências triviais.
- `password_hash`: string bcrypt (`$2a$`/`$2b$`, custo ≥ 12), **injetada via env**, nunca logada nem retornada.
- `role`: fixo `master`.
- Datas: `created_at`/`updated_at` gerenciadas pelo banco (nunca aceitas de fonte externa).

## Regras de Acesso (AuthZ)
| Operação | Mecanismo | Auth | Observação |
|----------|-----------|------|------------|
| Seed dos masters | migração SQL (`make migrate-up`) | operacional (acesso ao banco/CI) | Sem endpoint HTTP; não exposto na API. |
| Login dos masters | `POST /v1/auth/login` (feature `02`) | público | Credencial válida e `active=true` ⇒ `200` + tokens. |

> Esta feature **não** adiciona rota HTTP. A única "interface" é a migração.

## Contratos de API
- **Sem novo endpoint.** O resultado é observável via feature `02`:
  - `POST /v1/auth/login` com a credencial de um master semeado → `200` `TokenPair` (`role: "master"` no access token).
- Erros operacionais da migração (variável de env ausente, CPF inválido) **abortam a migração** com mensagem clara — não há resposta HTTP.

## Critérios de Aceitação
> Cada item mapeia para ≥1 cenário em `acceptance.feature`.

- [ ] Após `make migrate-up`, existem exatamente 2 usuários com e-mails `wendel@gwtech.com` e `gedalias@gwtech.com`.
- [ ] Ambos possuem `role='master'`, `manager_id IS NULL` e `active=true`.
- [ ] `password_hash` é um hash bcrypt (custo ≥ 12), **não** texto plano nem valor fixo versionado.
- [ ] Re-executar `make migrate-up` **não** duplica os masters (idempotência).
- [ ] Login (`POST /v1/auth/login`) com a credencial de cada master retorna `200` e um access token com `role=master`.
- [ ] E-mail duplicado (case-insensitive) não cria um segundo registro.
- [ ] Migração **falha** quando as variáveis de hash não estão definidas (fail-fast, sem senha previsível).
- [ ] `make migrate-down` (dev) remove apenas os dois seeds, sem afetar outros usuários.

## Dependências / Riscos
- Depende da feature `01` (migrações, `golang-migrate`) e `02` (tabela `users`, login JWT, RBAC, validação de CPF/bcrypt).
- Stack: `golang-migrate` com variáveis (`-v`/`psql -v`) para injetar os hashes; `bcrypt` (custo ≥ 12) gerado fora do versionamento.
- Risco: **vazamento de credencial** se o hash for fixado no SQL — mitigado por RN04 (env-injected) e rotação forçada.
- Risco: **senha inicial fraca/previsível** — mitigado por geração forte do hash fora do repositório e fail-fast quando ausente.
- Retrocompat (AGENTS.md §5): migração apenas aditiva; idempotente; `down` restrito aos dois seeds.
