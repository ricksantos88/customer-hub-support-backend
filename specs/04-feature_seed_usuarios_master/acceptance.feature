# language: pt

Funcionalidade: Seed de Usuários Master (Bootstrap de Administradores)
  Como operador de plataforma e responsável de segurança
  Quero que os usuários master iniciais sejam semeados via migração idempotente
  Para administrar o sistema desde o primeiro deploy sem expor credenciais no repositório

  Contexto: Banco e variáveis de seed
    Dado que um banco de dados limpo com as migrações da feature 02 aplicadas
    E que as variáveis "MASTER_WENDEL_PASSWORD_HASH" e "MASTER_GEDALIAS_PASSWORD_HASH" estão definidas com hashes bcrypt válidos

  # --- Caminho feliz ---
  Cenário: Migração semeia os dois masters
    Quando eu executo "make migrate-up"
    Então a tabela "users" deve conter um registro com email "wendel@gwtech.com"
    E a tabela "users" deve conter um registro com email "gedalias@gwtech.com"
    E ambos os registros devem ter "role" igual a "master"
    E ambos os registros devem ter "manager_id" igual a null
    E ambos os registros devem ter "active" igual a true
    E "created_at" deve estar preenchido e "updated_at" deve ser null

  Cenário: Senha é armazenada apenas como hash bcrypt
    Quando eu executo "make migrate-up"
    Então o "password_hash" de "wendel@gwtech.com" deve começar com "$2"
    E o "password_hash" não deve ser igual a nenhuma senha em texto plano

  # --- Idempotência ---
  Cenário: Re-executar a migração não duplica os masters
    Dado que a migração de seed já foi aplicada uma vez
    Quando eu executo "make migrate-up" novamente
    Então deve existir exatamente 1 registro com email "wendel@gwtech.com"
    E deve existir exatamente 1 registro com email "gedalias@gwtech.com"

  # --- Unicidade ---
  Cenário: Email já existente não cria um segundo registro
    Dado que já existe um usuário com email "wendel@gwtech.com"
    Quando eu executo a migração de seed
    Então nenhum novo registro com email "wendel@gwtech.com" deve ser criado

  # --- Segurança / fail-fast ---
  Cenário: Migração falha quando o hash de senha não está definido
    Dado que a variável "MASTER_WENDEL_PASSWORD_HASH" não está definida
    Quando eu executo "make migrate-up"
    Então a migração deve falhar com erro
    E nenhum master deve ser criado com senha previsível

  # --- Login (integração com feature 02) ---
  Cenário: Master semeado consegue autenticar
    Dado que a migração de seed foi aplicada
    Quando eu envio POST para "/v1/auth/login" com a credencial de "wendel@gwtech.com"
    Então o status da resposta deve ser 200
    E o access token deve conter "role" igual a "master"

  # --- Reversão (apenas dev) ---
  Cenário: Down remove apenas os seeds
    Dado que a migração de seed foi aplicada
    E que existe outro usuário "ana@ex.com" não pertencente ao seed
    Quando eu executo "make migrate-down" da migração de seed
    Então os registros "wendel@gwtech.com" e "gedalias@gwtech.com" não devem mais existir
    E o usuário "ana@ex.com" deve continuar existindo
