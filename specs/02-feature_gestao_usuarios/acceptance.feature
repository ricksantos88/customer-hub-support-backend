# language: pt

Funcionalidade: Cadastro e Gestão de Usuários com Roles, JWT e Hierarquia
  Como administrador, manager e visitante do sistema
  Quero registrar, autenticar e gerenciar usuários sob uma hierarquia de papéis
  Para controlar acesso e visibilidade conforme as regras de negócio

  Contexto: API no ar
    Dado que a aplicação está no ar com banco de dados disponível
    E que existem usuários semente "master" e "admin" ativos

  # --- Registro público ---
  Cenário: Registro público cria manager
    Quando eu envio POST para "/v1/register" com "data/register_valido.json"
    Então o status da resposta deve ser 201
    E o corpo deve conter "role" igual a "manager"
    E o corpo deve conter "manager_id" igual a null
    E o corpo deve conter "updated_at" igual a null
    E o corpo não deve conter o campo "password"

  Cenário: Registro força role manager mesmo recebendo outra role
    Quando eu envio POST para "/v1/register" com um corpo contendo "role" igual a "admin"
    Então o status da resposta deve ser 201
    E o corpo deve conter "role" igual a "manager"

  Cenário: Registro com email duplicado retorna conflito
    Dado que já existe um usuário com email "ana@ex.com"
    Quando eu envio POST para "/v1/register" com email "ana@ex.com"
    Então o status da resposta deve ser 409
    E o corpo deve conter "error.code" igual a "CONFLICT"

  Cenário: Registro com CPF inválido retorna erro de validação
    Quando eu envio POST para "/v1/register" com "data/register_cpf_invalido.json"
    Então o status da resposta deve ser 422
    E o corpo deve conter "error.details" referenciando o campo "document"

  Cenário: Registro com senha fraca retorna erro de validação
    Quando eu envio POST para "/v1/register" com senha "abc123"
    Então o status da resposta deve ser 422
    E o corpo deve conter "error.details" referenciando o campo "password"

  # --- Autenticação ---
  Cenário: Login válido retorna par de tokens
    Dado um usuário ativo "ana@ex.com" com senha "Str0ng@Pass"
    Quando eu envio POST para "/v1/auth/login" com essas credenciais
    Então o status da resposta deve ser 200
    E o corpo deve conter "access_token" não vazio
    E o corpo deve conter "refresh_token" não vazio
    E o corpo deve conter "expires_in" igual a 43200
    E o corpo não deve conter o campo "password"

  Cenário: Login de usuário inativo é negado genericamente
    Dado um usuário "joao@ex.com" com "active" igual a false
    Quando eu envio POST para "/v1/auth/login" com as credenciais corretas de "joao@ex.com"
    Então o status da resposta deve ser 401
    E a mensagem de erro não deve revelar que o usuário está inativo

  Cenário: Refresh rotaciona o token e revoga o anterior
    Dado um refresh token válido emitido para "ana@ex.com"
    Quando eu envio POST para "/v1/auth/refresh" com esse refresh token
    Então o status da resposta deve ser 200
    E um novo "access_token" e "refresh_token" devem ser retornados
    Quando eu envio POST para "/v1/auth/refresh" com o refresh token anterior
    Então o status da resposta deve ser 401

  # --- Hierarquia de criação ---
  Cenário: Master cria admin
    Dado que estou autenticado como "master"
    Quando eu envio POST para "/v1/users" com "role" igual a "admin"
    Então o status da resposta deve ser 201
    E o corpo deve conter "manager_id" igual ao meu próprio id

  Cenário: Admin cria manager e client
    Dado que estou autenticado como "admin"
    Quando eu envio POST para "/v1/users" com "role" igual a "manager"
    Então o status da resposta deve ser 201
    Quando eu envio POST para "/v1/users" com "role" igual a "client"
    Então o status da resposta deve ser 201

  Cenário: Manager não pode criar admin
    Dado que estou autenticado como "manager"
    Quando eu envio POST para "/v1/users" com "role" igual a "admin"
    Então o status da resposta deve ser 403

  Cenário: Client não pode criar usuários
    Dado que estou autenticado como "client"
    Quando eu envio POST para "/v1/users" com "role" igual a "client"
    Então o status da resposta deve ser 403

  # --- Visibilidade / escopo ---
  Cenário: Manager lista apenas usuários que criou
    Dado que estou autenticado como "manager" com id "M1"
    E que existem clients com "manager_id" igual a "M1" e outros com "manager_id" diferente
    Quando eu envio GET para "/v1/users"
    Então o status da resposta deve ser 200
    E todos os itens retornados devem ter "manager_id" igual a "M1"
    E nenhum item deve conter o campo "password"

  Cenário: Client não lista usuários
    Dado que estou autenticado como "client"
    Quando eu envio GET para "/v1/users"
    Então o status da resposta deve ser 403

  Cenário: Listagem aplica paginação
    Dado que estou autenticado como "admin"
    Quando eu envio GET para "/v1/users?limit=20&offset=0"
    Então o status da resposta deve ser 200
    E o corpo deve conter "pagination.limit" igual a 20
    E o corpo deve conter "pagination.total" maior ou igual a 0

  Cenário: Detalhe de recurso sem permissão retorna 404 uniforme
    Dado que estou autenticado como "manager"
    Quando eu envio GET para "/v1/users/{id}" de um usuário que não criei
    Então o status da resposta deve ser 404

  # --- Atualização ---
  Cenário: Usuário não altera a própria role via PUT
    Dado que estou autenticado como "manager"
    Quando eu envio PUT para "/v1/users/{meu_id}" tentando alterar "role" para "admin"
    Então a "role" do meu usuário deve permanecer "manager"

  Cenário: PUT nunca altera password, manager_id ou active
    Dado que estou autenticado como "admin"
    Quando eu envio PUT para "/v1/users/{id}" com "password", "manager_id" e "active" no corpo
    Então esses campos não devem ser alterados no registro
    E o corpo deve conter "updated_at" não nulo

  # --- Soft delete ---
  Cenário: Delete é lógico e bloqueia login
    Dado que estou autenticado como "admin"
    E que existe um usuário ativo "alvo@ex.com"
    Quando eu envio DELETE para "/v1/users/{id}" do usuário alvo
    Então o status da resposta deve ser 204
    E o registro deve continuar existindo com "active" igual a false
    Quando "alvo@ex.com" tenta fazer login
    Então o status da resposta deve ser 401

  Cenário: Manager só deleta usuários que criou
    Dado que estou autenticado como "manager" com id "M1"
    Quando eu envio DELETE para "/v1/users/{id}" de um usuário com "manager_id" diferente de "M1"
    Então o status da resposta deve ser 403

  # --- Troca de senha ---
  Cenário: Troca de senha exige senha antiga correta
    Dado que estou autenticado como "client"
    Quando eu envio POST para "/v1/users/{meu_id}/change-password" com "old_password" incorreta
    Então o status da resposta deve ser 401
    Quando eu envio o mesmo endpoint com "old_password" correta e "new_password" forte
    Então o status da resposta deve ser 204

  Cenário: Troca de senha rejeita nova senha fraca
    Dado que estou autenticado como "client"
    Quando eu envio POST para "/v1/users/{meu_id}/change-password" com "new_password" igual a "fraca"
    Então o status da resposta deve ser 422

  # --- updated_at ---
  Cenário: updated_at nulo na criação e preenchido após atualização
    Dado que estou autenticado como "admin"
    Quando eu crio um usuário
    Então o corpo deve conter "updated_at" igual a null
    Quando eu atualizo esse usuário via PUT
    Então o corpo deve conter "updated_at" não nulo

  # --- Rate limiting ---
  Cenário: Login excede rate limit
    Quando eu envio 6 requisições POST para "/v1/auth/login" em menos de um minuto
    Então ao menos a última resposta deve ter status 429