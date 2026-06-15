# Feature: Setup de Infraestrutura e Bootstrap da Aplicação

> Status: `draft`
> Autor: time backend  ·  Data: 2026-06-13

## Objetivo
Estabelecer a fundação executável da API REST em Go: estrutura de projeto (Clean Architecture), servidor HTTP versionado (`/v1`), carregamento de configuração via ambiente (12-factor), conexão com PostgreSQL com pool, sistema de migrações e endpoints de saúde (`/healthz`, `/readyz`). É a base sobre a qual todas as features de negócio serão construídas. Sem regra de domínio — entrega esqueleto, observabilidade mínima e confiabilidade (graceful shutdown).

## User Stories
- Como **desenvolvedor**, quero subir a API com um comando lendo config do ambiente para rodar local e em container sem alterar código.
- Como **operador (SRE)**, quero endpoints `/healthz` e `/readyz` para que orquestrador (k8s) saiba se o serviço está vivo e pronto.
- Como **operador**, quero migrações versionadas aplicáveis via comando para evoluir o schema de forma controlada e aditiva.
- Como **sistema**, quero pool de conexões com timeouts para resistir a picos e evitar exaustão do banco.
- Como **operador**, quero graceful shutdown para que deploys não derrubem requisições em andamento.

## Escopo
**Inclui:**
- Layout `cmd/ internal/ pkg/ api/ configs/ migrations/` (AGENTS.md §1).
- `main.go` fino: carrega config → conecta DB → monta router → sobe servidor → graceful shutdown.
- Servidor HTTP com middlewares base: RequestID, Recovery, StructuredLogging (`log/slog` JSON).
- Config via env (`pkg/config`) com validação e defaults.
- Conexão PostgreSQL (`internal/infrastructure/database`) com pool (`pgxpool`) e `Ping`.
- Migrações `golang-migrate` (arquivos `up/down`) + tabela de health check.
- Endpoints `GET /healthz` (liveness) e `GET /readyz` (readiness, checa DB).
- `docker-compose.yml` com Postgres + `Makefile` com alvos (run, test, migrate, lint).

**Não inclui:** autenticação, entidades de negócio (empresas/usuários), JWT, rate limit avançado, OpenTelemetry completo (apenas slog). Ficam para features seguintes.

## Modelos de Dados
Contratos formais em `data/_models/`. Resumo:

| Entidade | Schema | Descrição |
|----------|--------|-----------|
| `AppConfig` | `data/_models/app_config.schema.json` | Configuração da aplicação carregada do ambiente. |
| `HealthResponse` | `data/_models/health_response.schema.json` | Corpo de resposta de `/healthz` e `/readyz`. |

## Regras de Negócio (Infra)
- **RN01**: Config obrigatória ausente ou inválida ⇒ a aplicação **falha no boot** (fail-fast), nunca sobe com default inseguro.
- **RN02**: `APP_ENV=production` exige `DB_SSLMODE` ∈ {`require`,`verify-full`}; recusar `disable` em produção.
- **RN03**: Pool de conexões respeita `DB_MAX_CONNS` (default 10) e `DB_CONN_TIMEOUT` (default 5s).
- **RN04**: `/readyz` retorna `200` somente se o `Ping` ao banco responder dentro do timeout; senão `503`.
- **RN05**: `/healthz` (liveness) responde `200` sem tocar o banco — indica apenas que o processo está vivo.
- **RN06**: Recebido `SIGINT`/`SIGTERM`, o servidor para de aceitar conexões e drena as ativas em até `SHUTDOWN_TIMEOUT` (default 15s) antes de encerrar.
- **RN07**: Migrações são **apenas aditivas** (AGENTS.md §5). `down` existe para reverter em dev, nunca para apagar dados em produção.

## Validações Técnicas
- `APP_PORT`: inteiro 1–65535 (default `8080`).
- `APP_ENV`: enum `development|staging|production`.
- `DB_DSN` **ou** os campos discretos (`DB_HOST`, `DB_PORT`, `DB_USER`, `DB_PASSWORD`, `DB_NAME`, `DB_SSLMODE`) — se `DB_DSN` ausente, todos os discretos obrigatórios.
- `DB_PASSWORD` e `JWT_SECRET` (reservado p/ feature futura): **segredos** — nunca logados, nunca em `configs/*.yaml`, só em env. Redação obrigatória em log (AGENTS.md §6).
- `LOG_LEVEL`: enum `debug|info|warn|error` (default `info`).
- Timeouts: `READ_TIMEOUT`, `WRITE_TIMEOUT`, `IDLE_TIMEOUT` em segundos, > 0.

## Regras de Acesso (AuthZ)
| Endpoint | Método | Auth | Papéis permitidos |
|----------|--------|------|-------------------|
| `/healthz` | `GET` | público | todos |
| `/readyz` | `GET` | público | todos |

(Endpoints de infra são públicos por natureza; sem dados sensíveis no corpo.)

## Contratos de API
- `GET /healthz` → `200` `HealthResponse{status:"ok"}`.
- `GET /readyz` → `200` `HealthResponse{status:"ok", checks:{database:"ok"}}` · `503` `HealthResponse{status:"degraded", checks:{database:"fail"}}`.
- Erros e respostas no formato JSON padronizado (AGENTS.md §3).

## Critérios de Aceitação
> Cada item mapeia para ≥1 cenário em `acceptance.feature`.

- [ ] A aplicação sobe lendo configuração exclusivamente do ambiente.
- [ ] Config obrigatória ausente/inválida aborta o boot com erro claro (fail-fast).
- [ ] `APP_ENV=production` com `DB_SSLMODE=disable` impede o boot.
- [ ] `GET /healthz` responde `200` sem depender do banco.
- [ ] `GET /readyz` responde `200` quando o banco está acessível.
- [ ] `GET /readyz` responde `503` quando o banco está indisponível.
- [ ] Migrações aplicam e revertem com `make migrate-up` / `make migrate-down`.
- [ ] Pool de conexões respeita limites e timeouts configurados.
- [ ] `SIGTERM` dispara graceful shutdown drenando requisições ativas.
- [ ] Logs saem em JSON estruturado (`log/slog`) sem expor segredos.
- [ ] `RequestID` é gerado e propagado em log e header de resposta.

## Dependências / Riscos
- Primeira feature do projeto — não depende de nenhuma anterior. Habilita todas as próximas.
- Stack: Go 1.22+, `jackc/pgx/v5` (+ `pgxpool`), `golang-migrate`, `chi` (roteador `net/http`, AGENTS.md §2), `log/slog`.
- Risco: segredos em config — mitigado por RN/validação e redação em log.