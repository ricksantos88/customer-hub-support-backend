# Customer Hub Support — Backend

REST API em Go para gerenciamento de empresas, usuários e autenticação JWT. Arquitetura em camadas (Domain → Application → Infrastructure → Interfaces), banco PostgreSQL e migrações versionadas.

## Requisitos

- Go 1.25+
- Docker e Docker Compose
- `make`

## Setup rápido

```bash
# Sobe o banco, roda as migrações e inicia a API
make dev
```

O comando `dev`:
1. Cria o `.env` a partir do `.env.example` se não existir
2. Instala a CLI `migrate` com driver postgres
3. Sobe o container PostgreSQL via Docker Compose
4. Aguarda o banco ficar saudável
5. Executa todas as migrações
6. Inicia a API

## Variáveis de ambiente

Copie `.env.example` e ajuste os valores:

```bash
cp .env.example .env
```

| Variável     | Padrão                                                        | Descrição              |
|--------------|---------------------------------------------------------------|------------------------|
| `DB_DSN`     | `postgres://hub:hub@localhost:5432/customer_hub?sslmode=disable` | Connection string do banco |
| `JWT_SECRET` | `change_me_to_a_long_random_secret`                           | Segredo para assinar JWT |
| `PORT`       | `8080`                                                        | Porta HTTP da API      |

## Comandos disponíveis

| Comando             | Descrição                                      |
|---------------------|------------------------------------------------|
| `make dev`          | Setup completo e inicia a API (recomendado)    |
| `make run`          | Inicia a API (banco já deve estar no ar)       |
| `make build`        | Compila o binário em `bin/api`                 |
| `make test`         | Roda os testes com `-race` e exibe cobertura   |
| `make lint`         | Executa o `golangci-lint`                      |
| `make migrate-up`   | Aplica todas as migrações pendentes            |
| `make migrate-down` | Reverte a última migração                      |
| `make mock`         | Regenera os mocks com `mockgen`                |
| `make docker-up`    | Sobe apenas o container do PostgreSQL          |
| `make docker-down`  | Para e remove os containers                    |
| `make setup`        | Instala as ferramentas de desenvolvimento      |

## Endpoints

A API expõe documentação interativa (Swaggor) em `http://localhost:8080/swaggor/`.

### Público

| Método | Rota        | Descrição                                          |
|--------|-------------|----------------------------------------------------|
| POST   | `/registry` | Cria empresa matriz + usuário admin em uma transação |
| POST   | `/auth/login`   | Autentica e retorna `access_token` (15min) + `refresh_token` (7d) |
| POST   | `/auth/refresh` | Rotaciona o `refresh_token` e emite novo par       |

### Protegido (Bearer JWT)

| Método | Rota               | Descrição                          |
|--------|--------------------|------------------------------------|
| POST   | `/auth/logout`     | Revoga o refresh token do usuário  |
| GET    | `/companies`       | Lista empresas (paginado)          |
| GET    | `/companies/{id}`  | Busca empresa por ID               |
| POST   | `/companies`       | Cria nova empresa                  |
| PUT    | `/companies/{id}`  | Atualiza empresa (completo)        |
| PATCH  | `/companies/{id}`  | Atualiza empresa (parcial)         |
| DELETE | `/companies/{id}`  | Desativa empresa (soft-delete)     |
| GET    | `/users`           | Lista usuários (paginado)          |
| GET    | `/users/{id}`      | Busca usuário por ID               |
| POST   | `/users`           | Cria novo usuário                  |
| PUT    | `/users/{id}`      | Atualiza usuário (completo)        |
| PATCH  | `/users/{id}`      | Atualiza usuário (parcial)         |
| DELETE | `/users/{id}`      | Desativa usuário (soft-delete)     |

### Roles

| Role          | Permissões                                               |
|---------------|----------------------------------------------------------|
| `master`      | Acesso total — gerencia todas as empresas e usuários     |
| `admin`       | Gerencia a própria empresa e seus usuários               |
| `manager`     | Acesso de leitura + gestão restrita                      |
| `single_user` | Acesso básico                                            |

## Estrutura do projeto

```
cmd/api/          # Entrypoint
internal/
  domain/         # Entidades e interfaces de repositório
  application/    # Use cases (regras de negócio)
  infrastructure/ # Implementações: banco de dados, repositórios
  interfaces/http # Handlers, middleware e router
migrations/       # Arquivos SQL versionados (golang-migrate)
pkg/              # Pacotes utilitários compartilhados
specs/            # Especificações de features e testes de aceitação
```

## Testes

```bash
make test
```

Roda testes unitários nos pacotes `domain` e `application` com detecção de race condition. O relatório de cobertura é salvo em `coverage.out`.

## Migrações

```bash
# Aplicar
make migrate-up

# Reverter
make migrate-down
```

As migrações ficam em `migrations/` e seguem o padrão `{versão}_{nome}.{up|down}.sql`.
