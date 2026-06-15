# language: pt

Funcionalidade: Setup de Infraestrutura e Bootstrap da Aplicação
  Como operador e desenvolvedor
  Quero uma base executável com config, banco, saúde e shutdown
  Para construir as features de negócio sobre fundação confiável

  Contexto: Ambiente base
    Dado que as variáveis de ambiente mínimas estão definidas
    E que um PostgreSQL está acessível conforme a configuração

  # --- Boot e configuração ---
  Cenário: Aplicação sobe lendo config do ambiente
    Dado que "APP_PORT=8080" e "APP_ENV=development" estão definidos
    E que a configuração de banco é válida
    Quando eu inicio a aplicação
    Então o servidor HTTP deve escutar na porta 8080
    E os logs de boot devem sair em JSON estruturado
    E nenhum segredo (DB_PASSWORD) deve aparecer nos logs

  Cenário: Boot falha com config obrigatória ausente (fail-fast)
    Dado que a variável "DB_NAME" não está definida e "DB_DSN" também não
    Quando eu inicio a aplicação
    Então o processo deve encerrar com código diferente de zero
    E a mensagem de erro deve indicar a configuração ausente

  Cenário: Boot recusa SSL inseguro em produção
    Dado que "APP_ENV=production" e "DB_SSLMODE=disable" estão definidos
    Quando eu inicio a aplicação
    Então o processo deve encerrar com código diferente de zero
    E a mensagem de erro deve conter "DB_SSLMODE"

  # --- Liveness ---
  Cenário: Healthz responde sem depender do banco
    Dado que a aplicação está no ar
    E que o banco de dados está indisponível
    Quando eu envio uma requisição GET para "/healthz"
    Então o status da resposta deve ser 200
    E o corpo deve conter "status" igual a "ok"

  # --- Readiness ---
  Cenário: Readyz responde 200 quando o banco está acessível
    Dado que a aplicação está no ar
    E que o banco de dados responde ao ping
    Quando eu envio uma requisição GET para "/readyz"
    Então o status da resposta deve ser 200
    E o corpo deve conter "checks.database" igual a "ok"

  Cenário: Readyz responde 503 quando o banco está indisponível
    Dado que a aplicação está no ar
    E que o banco de dados não responde ao ping dentro do timeout
    Quando eu envio uma requisição GET para "/readyz"
    Então o status da resposta deve ser 503
    E o corpo deve conter "status" igual a "degraded"
    E o corpo deve conter "checks.database" igual a "fail"

  # --- Observabilidade ---
  Cenário: Request ID é gerado e propagado
    Dado que a aplicação está no ar
    Quando eu envio uma requisição GET para "/healthz" sem header "X-Request-ID"
    Então a resposta deve conter o header "X-Request-ID"
    E o log da requisição deve conter o mesmo "request_id"

  # --- Migrações ---
  Cenário: Migrações aplicam e revertem
    Dado um banco de dados limpo
    Quando eu executo "make migrate-up"
    Então a tabela "schema_migrations" deve registrar a versão mais recente
    E a tabela de health check deve existir
    Quando eu executo "make migrate-down"
    Então a migração deve ser revertida sem erro

  # --- Confiabilidade ---
  Cenário: Graceful shutdown drena requisições ativas
    Dado que a aplicação está processando uma requisição em andamento
    Quando o processo recebe o sinal "SIGTERM"
    Então o servidor deve parar de aceitar novas conexões
    E a requisição em andamento deve concluir antes do encerramento
    E o processo deve encerrar dentro de "SHUTDOWN_TIMEOUT"

  # --- Pool de conexões ---
  Cenário: Pool respeita limite máximo de conexões
    Dado que "DB_MAX_CONNS=5" está definido
    Quando a aplicação abre conexões com o banco
    Então o número de conexões simultâneas no pool não deve exceder 5
