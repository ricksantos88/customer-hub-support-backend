# language: pt

Funcionalidade: Autenticação e Gestão de Entidades

  Contexto: Estado base do sistema
    Dado que o banco de dados está limpo
    E que existe uma empresa matriz ativa com id="cia-1"
    E que existe um usuário master com email "master@system.com" e senha "Master@123"
    E que existe um usuário admin com email "admin@empresa.com" e senha "Admin@123" vinculado à empresa "cia-1"
    E que existe um usuário manager com email "manager@empresa.com" e senha "Manager@123" vinculado à empresa "cia-1"
    E que existe um usuário single_user com email "user@empresa.com" e senha "User@1234" vinculado à empresa "cia-1"

  # ─── LOGIN ────────────────────────────────────────────────────────────────────

  Cenário: Login com credenciais válidas
    Quando eu envio POST para "/auth/login" com o payload "login_credentials.json"
    Então o status deve ser 200
    E a resposta deve conter "access_token"
    E a resposta deve conter "refresh_token"
    E o "access_token" deve expirar em 15 minutos
    E o "refresh_token" deve expirar em 7 dias

  Cenário: Login com senha incorreta
    Quando eu envio POST para "/auth/login" com email "admin@empresa.com" e senha "errada"
    Então o status deve ser 401
    E a mensagem de erro deve ser "invalid credentials"

  Cenário: Login com usuário inativo
    Dado que o usuário "admin@empresa.com" está com active=false
    Quando eu envio POST para "/auth/login" com as credenciais do admin
    Então o status deve ser 403
    E a mensagem de erro deve ser "account disabled"

  Cenário: Login sem campo email
    Quando eu envio POST para "/auth/login" sem o campo "email"
    Então o status deve ser 422
    E a resposta deve conter erro no campo "email"

  # ─── REFRESH TOKEN ────────────────────────────────────────────────────────────

  Cenário: Renovar access token com refresh token válido
    Dado que estou autenticado como admin e possuo um refresh_token válido
    Quando eu envio POST para "/auth/refresh" com o payload "refresh_payload.json"
    Então o status deve ser 200
    E a resposta deve conter novo "access_token"
    E a resposta deve conter novo "refresh_token"
    E o refresh token anterior deve estar revogado no banco

  Cenário: Tentar renovar com refresh token expirado
    Dado que possuo um refresh_token expirado
    Quando eu envio POST para "/auth/refresh" com esse token
    Então o status deve ser 401
    E a mensagem de erro deve ser "token expired"

  Cenário: Tentar renovar com refresh token revogado
    Dado que possuo um refresh_token já revogado
    Quando eu envio POST para "/auth/refresh" com esse token
    Então o status deve ser 401
    E a mensagem de erro deve ser "token revoked"

  # ─── LOGOUT ───────────────────────────────────────────────────────────────────

  Cenário: Logout com token válido
    Dado que estou autenticado como admin
    Quando eu envio POST para "/auth/logout" com o Authorization header
    Então o status deve ser 204
    E o refresh token do usuário deve ter revoked_at preenchido no banco

  Cenário: Logout sem token
    Quando eu envio POST para "/auth/logout" sem o header Authorization
    Então o status deve ser 401

  # ─── MIDDLEWARE JWT ───────────────────────────────────────────────────────────

  Cenário: Acessar rota protegida sem token
    Quando eu envio GET para "/companies" sem o header Authorization
    Então o status deve ser 401
    E a mensagem de erro deve ser "missing token"

  Cenário: Acessar rota protegida com token expirado
    Dado que possuo um access_token expirado
    Quando eu envio GET para "/companies" com esse token
    Então o status deve ser 401
    E a mensagem de erro deve ser "token expired"

  # ─── COMPANIES CRUD ───────────────────────────────────────────────────────────

  Cenário: Master lista todas as empresas
    Dado que estou autenticado como master
    Quando eu envio GET para "/companies"
    Então o status deve ser 200
    E a resposta deve conter lista paginada com campo "data" e "meta"

  Cenário: Admin lista apenas sua hierarquia de empresas
    Dado que estou autenticado como admin da empresa "cia-1"
    Quando eu envio GET para "/companies"
    Então o status deve ser 200
    E a resposta deve conter apenas empresas da hierarquia de "cia-1"

  Cenário: Manager visualiza apenas sua própria empresa
    Dado que estou autenticado como manager da empresa "cia-1"
    Quando eu envio GET para "/companies/cia-1"
    Então o status deve ser 200
    E a resposta deve conter os dados da empresa "cia-1"

  Cenário: Manager tenta listar todas as empresas
    Dado que estou autenticado como manager
    Quando eu envio GET para "/companies"
    Então o status deve ser 403

  Cenário: Master cria nova empresa
    Dado que estou autenticado como master
    Quando eu envio POST para "/companies" com o payload "company_create.json"
    Então o status deve ser 201
    E a resposta deve conter o id da empresa criada

  Cenário: Admin tenta criar uma matriz
    Dado que estou autenticado como admin
    Quando eu envio POST para "/companies" com type="matriz"
    Então o status deve ser 403
    E a mensagem de erro deve ser "admin cannot create headquarters"

  Cenário: Admin atualiza dados da sua empresa filial
    Dado que estou autenticado como admin da empresa "cia-1"
    E existe uma filial "filial-1" vinculada à "cia-1"
    Quando eu envio PUT para "/companies/filial-1" com dados atualizados
    Então o status deve ser 200

  Cenário: Master desativa empresa (soft delete)
    Dado que estou autenticado como master
    Quando eu envio DELETE para "/companies/cia-1"
    Então o status deve ser 200
    E a empresa "cia-1" deve ter active=false no banco
    E a empresa ainda deve existir no banco

  Cenário: Admin tenta desativar empresa
    Dado que estou autenticado como admin
    Quando eu envio DELETE para "/companies/cia-1"
    Então o status deve ser 403

  # ─── USERS CRUD ───────────────────────────────────────────────────────────────

  Cenário: Master lista todos os usuários
    Dado que estou autenticado como master
    Quando eu envio GET para "/users"
    Então o status deve ser 200
    E a resposta deve conter lista paginada de todos os usuários

  Cenário: Admin lista usuários da sua empresa
    Dado que estou autenticado como admin da empresa "cia-1"
    Quando eu envio GET para "/users"
    Então o status deve ser 200
    E a resposta deve conter apenas usuários com company_id="cia-1"

  Cenário: Manager lista usuários da sua empresa
    Dado que estou autenticado como manager da empresa "cia-1"
    Quando eu envio GET para "/users"
    Então o status deve ser 200
    E a resposta deve conter apenas usuários com company_id="cia-1"

  Cenário: single_user tenta listar usuários
    Dado que estou autenticado como single_user
    Quando eu envio GET para "/users"
    Então o status deve ser 403

  Cenário: single_user visualiza apenas o próprio perfil
    Dado que estou autenticado como single_user com id="usr-4"
    Quando eu envio GET para "/users/usr-4"
    Então o status deve ser 200

  Cenário: single_user tenta visualizar outro usuário
    Dado que estou autenticado como single_user com id="usr-4"
    Quando eu envio GET para "/users/usr-2"
    Então o status deve ser 403

  Cenário: Admin cria usuário manager para sua empresa
    Dado que estou autenticado como admin da empresa "cia-1"
    Quando eu envio POST para "/users" com o payload "user_create.json" com role="manager" e company_id="cia-1"
    Então o status deve ser 201

  Cenário: Admin tenta criar usuário com role admin
    Dado que estou autenticado como admin
    Quando eu envio POST para "/users" com role="admin"
    Então o status deve ser 403
    E a mensagem de erro deve ser "admin cannot assign role admin or master"

  Cenário: Manager tenta criar usuário
    Dado que estou autenticado como manager
    Quando eu envio POST para "/users" com dados válidos
    Então o status deve ser 403

  Cenário: Admin atualiza dados de usuário da sua empresa
    Dado que estou autenticado como admin da empresa "cia-1"
    E existe o usuário "usr-3" com company_id="cia-1"
    Quando eu envio PUT para "/users/usr-3" com dados atualizados
    Então o status deve ser 200

  Cenário: Manager atualiza apenas o próprio perfil
    Dado que estou autenticado como manager com id="usr-3"
    Quando eu envio PATCH para "/users/usr-3" com dados atualizados
    Então o status deve ser 200

  Cenário: Manager tenta atualizar outro usuário
    Dado que estou autenticado como manager com id="usr-3"
    Quando eu envio PATCH para "/users/usr-2"
    Então o status deve ser 403

  Cenário: Admin desativa usuário da sua empresa
    Dado que estou autenticado como admin da empresa "cia-1"
    Quando eu envio DELETE para "/users/usr-3"
    Então o status deve ser 200
    E o usuário "usr-3" deve ter active=false no banco

  # ─── PAGINAÇÃO ────────────────────────────────────────────────────────────────

  Cenário: Listagem com paginação customizada
    Dado que estou autenticado como master
    Quando eu envio GET para "/users?page=2&limit=5"
    Então o status deve ser 200
    E a resposta deve conter "meta.page"=2 e "meta.limit"=5

  Cenário: Listagem com limit acima do máximo
    Dado que estou autenticado como master
    Quando eu envio GET para "/users?limit=500"
    Então o status deve ser 422
    E a mensagem de erro deve conter "limit max is 100"

  # ─── SWAGGER / SWAGGOR ───────────────────────────────────────────────────────

  Cenário: Swagger UI disponível
    Quando eu acesso "/swaggor/"
    Então o status deve ser 200
    E a resposta deve conter HTML do Swagger UI

  Cenário: Spec JSON disponível
    Quando eu acesso "/swaggor/doc.json"
    Então o status deve ser 200
    E a resposta deve ser um JSON válido com campo "paths"
