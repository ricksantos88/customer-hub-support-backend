# language: pt

Funcionalidade: Empresas e Filiais (Cadastro, Hierarquia e Vínculos)
  Como master, admin e manager
  Quero cadastrar e gerenciar empresas e filiais com vínculos de usuários e clientes
  Para refletir a estrutura de negócio sob controle de acesso por papel e vínculo

  Contexto: API no ar
    Dado que a aplicação está no ar com banco de dados disponível
    E que existem usuários ativos "master", "admin", "manager" e "client"

  # --- Criação de empresa ---
  Cenário: Admin cria empresa e é vinculado automaticamente
    Dado que estou autenticado como "admin"
    Quando eu envio POST para "/v1/companies" com "data/company_valida.json"
    Então o status da resposta deve ser 201
    E o corpo deve conter "registration_status" igual a "ativa"
    E o corpo deve conter "active" igual a true
    E o corpo deve conter "updated_at" igual a null
    E deve existir um vínculo em "user_companies" entre meu usuário e a empresa criada

  Cenário: CNPJ com dígito verificador inválido é rejeitado
    Dado que estou autenticado como "admin"
    Quando eu envio POST para "/v1/companies" com "data/company_cnpj_invalido.json"
    Então o status da resposta deve ser 422
    E o corpo deve conter "error.details" referenciando o campo "cnpj"

  Cenário: CNPJ duplicado entre empresas ativas retorna conflito
    Dado que estou autenticado como "admin"
    E que já existe uma empresa ativa com CNPJ "12345678000195"
    Quando eu envio POST para "/v1/companies" com o mesmo CNPJ
    Então o status da resposta deve ser 409
    E o corpo deve conter "error.code" igual a "CONFLICT"

  Cenário: Endereço incompleto é rejeitado
    Dado que estou autenticado como "admin"
    Quando eu envio POST para "/v1/companies" sem o campo "address.city"
    Então o status da resposta deve ser 422
    E o corpo deve conter "error.details" referenciando o campo "address.city"

  Cenário: Regime tributário fora do enum é rejeitado
    Dado que estou autenticado como "admin"
    Quando eu envio POST para "/v1/companies" com "tax_regime" igual a "invalido"
    Então o status da resposta deve ser 422

  # --- Filiais ---
  Cenário: Manager cria filial sob matriz à qual está vinculado
    Dado que estou autenticado como "manager" vinculado à empresa "C1"
    Quando eu envio POST para "/v1/branches" com "company_id" igual a "C1"
    Então o status da resposta deve ser 201
    E o corpo deve conter "company_id" igual a "C1"
    E devo ser vinculado automaticamente à filial criada

  Cenário: Criar filial sob matriz não vinculada é negado
    Dado que estou autenticado como "manager" não vinculado à empresa "C2"
    Quando eu envio POST para "/v1/branches" com "company_id" igual a "C2"
    Então o status da resposta deve ser 404

  Cenário: company_id da filial é imutável
    Dado que estou autenticado como "admin"
    E que existe uma filial vinculada à matriz "C1"
    Quando eu envio PUT para "/v1/branches/{id}" tentando alterar "company_id" para "C2"
    Então o "company_id" da filial deve permanecer "C1"

  # --- Escopo do manager ---
  Cenário: Manager lista apenas empresas vinculadas
    Dado que estou autenticado como "manager" vinculado apenas à empresa "C1"
    Quando eu envio GET para "/v1/companies"
    Então o status da resposta deve ser 200
    E todos os itens retornados devem estar entre minhas empresas vinculadas

  Cenário: Manager acessando empresa não vinculada recebe 404
    Dado que estou autenticado como "manager" não vinculado à empresa "C2"
    Quando eu envio GET para "/v1/companies/C2"
    Então o status da resposta deve ser 404

  # --- Client ---
  Cenário: Client não pode criar empresa
    Dado que estou autenticado como "client"
    Quando eu envio POST para "/v1/companies" com "data/company_valida.json"
    Então o status da resposta deve ser 403

  Cenário: Client consulta apenas suas empresas vinculadas
    Dado que estou autenticado como "client" com id "CL1" vinculado às empresas "C1"
    Quando eu envio GET para "/v1/clients/CL1/companies"
    Então o status da resposta deve ser 200
    E todos os itens retornados devem estar entre as empresas vinculadas ao cliente "CL1"

  Cenário: Client não consulta empresas de outro cliente
    Dado que estou autenticado como "client" com id "CL1"
    Quando eu envio GET para "/v1/clients/CL2/companies"
    Então o status da resposta deve ser 404

  # --- Soft delete em cascata ---
  Cenário: Desativar matriz desativa filiais em cascata
    Dado que estou autenticado como "admin"
    E que a empresa "C1" possui as filiais "B1" e "B2" ativas
    Quando eu envio DELETE para "/v1/companies/C1"
    Então o status da resposta deve ser 204
    E a empresa "C1" deve continuar existindo com "active" igual a false
    E as filiais "B1" e "B2" devem ter "active" igual a false

  # --- Vínculos de usuários ---
  Cenário: Vincular usuários master/admin/manager a uma empresa
    Dado que estou autenticado como "admin"
    Quando eu envio POST para "/v1/companies/C1/users" com user_ids de papéis "manager"
    Então o status da resposta deve ser 201
    E os vínculos devem existir em "user_companies"

  Cenário: Vincular client em user_companies é rejeitado
    Dado que estou autenticado como "admin"
    Quando eu envio POST para "/v1/companies/C1/users" com o id de um usuário role "client"
    Então o status da resposta deve ser 422

  Cenário: Vínculo duplicado retorna conflito
    Dado que estou autenticado como "admin"
    E que o usuário "U1" já está vinculado à empresa "C1"
    Quando eu envio POST para "/v1/companies/C1/users" com o id "U1"
    Então o status da resposta deve ser 409

  Cenário: Desvincular usuário de uma empresa
    Dado que estou autenticado como "admin"
    E que o usuário "U1" está vinculado à empresa "C1"
    Quando eu envio DELETE para "/v1/companies/C1/users/U1"
    Então o status da resposta deve ser 204
    E o vínculo entre "U1" e "C1" não deve mais existir

  # --- Listagem / filtros ---
  Cenário: Listagem aplica paginação, filtro e ordenação
    Dado que estou autenticado como "admin"
    Quando eu envio GET para "/v1/companies?limit=20&offset=0&city=São Paulo&tax_regime=lucro_real&sort=legal_name:asc"
    Então o status da resposta deve ser 200
    E o corpo deve conter "pagination.limit" igual a 20
    E os itens devem estar filtrados por cidade "São Paulo" e regime "lucro_real"

  # --- updated_at ---
  Cenário: updated_at nulo na criação e preenchido após atualização
    Dado que estou autenticado como "admin"
    Quando eu crio uma empresa
    Então o corpo deve conter "updated_at" igual a null
    Quando eu atualizo essa empresa via PUT
    Então o corpo deve conter "updated_at" não nulo

  # --- AuthN ---
  Cenário: Acesso sem token é negado
    Dado que não envio o header "Authorization"
    Quando eu envio GET para "/v1/companies"
    Então o status da resposta deve ser 401