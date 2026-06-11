# language: pt

Funcionalidade: Seed de dados iniciais via migration

  Contexto:
    Dado que a migration 000004_seed_initial_data foi aplicada

  Cenário: Empresa matriz existe com dados corretos
    Quando consulto a empresa com id "00000000-0000-0000-0000-000000000001"
    Então o campo "type" é "matriz"
    E o campo "cnpj" é "11222333000181"
    E o campo "razao_social" é "Tech Hub Matriz Ltda"
    E o campo "active" é verdadeiro
    E o campo "parent_company_id" é nulo

  Cenário: Empresa filial existe e aponta para a matriz
    Quando consulto a empresa com id "00000000-0000-0000-0000-000000000002"
    Então o campo "type" é "filial"
    E o campo "cnpj" é "44555666000195"
    E o campo "parent_company_id" é "00000000-0000-0000-0000-000000000001"
    E o campo "active" é verdadeiro

  Esquema do Cenário: Login funciona para todos os usuários seed
    Dado que faço POST em "/auth/login" com email "<email>" e senha "<senha>"
    Então recebo status 200
    E o body contém "access_token"
    E o body contém "refresh_token"
    E o campo "role" no token é "<role>"

    Exemplos:
      | email                     | senha          | role          |
      | master@techhub.com.br     | Master@123     | master        |
      | admin@techhub.com.br      | Admin@123      | admin         |
      | manager@techhub.com.br    | Manager@123    | manager       |
      | admin.sp@techhub.com.br   | AdminSP@123    | admin         |
      | manager.sp@techhub.com.br | ManagerSP@123  | manager       |
      | user.sp@techhub.com.br    | User@123       | single_user   |

  Cenário: Usuários da matriz estão vinculados à empresa correta
    Dado que consulto usuários pelo email
    Então "master@techhub.com.br" tem company_id "00000000-0000-0000-0000-000000000001"
    E "admin@techhub.com.br" tem company_id "00000000-0000-0000-0000-000000000001"
    E "manager@techhub.com.br" tem company_id "00000000-0000-0000-0000-000000000001"

  Cenário: Usuários da filial estão vinculados à empresa correta
    Então "admin.sp@techhub.com.br" tem company_id "00000000-0000-0000-0000-000000000002"
    E "manager.sp@techhub.com.br" tem company_id "00000000-0000-0000-0000-000000000002"
    E "user.sp@techhub.com.br" tem company_id "00000000-0000-0000-0000-000000000002"

  Cenário: Migration é idempotente
    Quando aplico a migration 000004 novamente
    Então o número de empresas com prefixo "00000000-0000-0000-0000-" permanece 2
    E o número de usuários seed permanece 6

  Cenário: Down migration remove apenas registros do seed
    Quando reverto a migration 000004
    Então nenhuma empresa com cnpj "11222333000181" existe
    Então nenhuma empresa com cnpj "44555666000195" existe
    Então nenhum usuário com email "master@techhub.com.br" existe
    E as tabelas "companies" e "users" ainda existem no banco
