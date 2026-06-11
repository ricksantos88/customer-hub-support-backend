# language: pt

Funcionalidade: Cadastros Iniciais (Empresas e Usuários)

  Contexto: Dados base do sistema
    Dado que o banco de dados está limpo
    E que existe um usuário master com email "master@system.com" e senha "Master@123"

  # Cenários do endpoint público /registry
  Cenário: Registrar nova matriz e manager com sucesso
    Quando eu envio uma requisição POST para "/registry" com o payload "payload_registro_combinado.json"
    Então o status da resposta deve ser 201
    E a resposta deve conter "company.id" e "user.id"
    E a empresa deve ter tipo "matriz"
    E o usuário deve ter role "manager"
    E a senha não deve ser retornada no corpo

  Cenário: Tentar registrar com CNPJ já existente
    Dado que já existe uma empresa com CNPJ "12345678000199"
    Quando eu envio uma requisição POST para "/registry" com mesmo CNPJ
    Então o status deve ser 409
    E a mensagem de erro deve ser "CNPJ já cadastrado"

  Cenário: Tentar registrar com email já existente
    Dado que já existe um usuário com email "admin@empresa.com"
    Quando eu envio uma requisição POST para "/registry" com o mesmo email
    Então o status deve ser 409
    E a mensagem de erro deve ser "Email já cadastrado"

  Cenário: Registrar com dados inválidos (CNPJ incorreto)
    Quando eu envio uma requisição POST para "/registry" com CNPJ "11111111111111"
    Então o status deve ser 422
    E a resposta deve conter um campo de erro "cnpj"

  # Cenários de endpoints internos autenticados
  Cenário: Admin cria uma filial para sua própria matriz
    Dado que estou autenticado como admin da matriz "Matriz A" (id=1)
    Quando eu envio uma requisição POST para "/companies" com os dados de uma filial contendo "parent_company_id=1"
    Então o status deve ser 201
    E a empresa criada deve ter type="filial"
    E o campo parent_company_id deve apontar para a matriz correta

  Cenário: Admin tenta criar uma matriz (sem parent_company_id)
    Dado que estou autenticado como admin
    Quando eu envio uma requisição POST para "/companies" com type="matriz" e sem parent_company_id
    Então o status deve ser 403
    E a mensagem de erro deve ser "Admin não pode criar matrizes"

  Cenário: Admin cria um usuário com role manager para sua empresa
    Dado que estou autenticado como admin da empresa 1
    Quando eu envio uma requisição POST para "/users" com role="manager" e company_id=1
    Então o status deve ser 201
    E o usuário criado deve ter role "manager"

  Cenário: Admin tenta criar um usuário com role admin
    Dado que estou autenticado como admin
    Quando eu envio uma requisição POST para "/users" com role="admin"
    Então o status deve ser 403
    E a mensagem de erro deve ser "Admin não pode criar usuários com role admin ou master"

  Cenário: Master cria um usuário master
    Dado que estou autenticado como master
    Quando eu envio uma requisição POST para "/users" com role="master" e company_id=1
    Então o status deve ser 201
    E o usuário master é criado

  # Validações de campos obrigatórios
  Cenário: Tentar cadastrar empresa sem CNPJ
    Quando eu envio uma requisição POST para "/companies" sem o campo "cnpj"
    Então o status deve ser 422
    E a resposta deve indicar que o campo cnpj é obrigatório

  Cenário: Tentar cadastrar usuário com senha fraca
    Quando eu envio uma requisição POST para "/users" com senha "123"
    Então o status deve ser 422
    E a mensagem deve conter "senha deve ter no mínimo 8 caracteres, uma maiúscula, um número e um símbolo"

  # Auditoria e soft delete
  Cenário: Desativar uma empresa (soft delete)
    Dado que existe uma empresa ativa
    Quando eu autenticado como master envio PATCH para "/companies/{id}" com {"active": false}
    Então o status deve ser 200
    E a empresa ainda existe no banco com active=false
    E os endpoints de listagem para usuários comuns não a exibem

  Cenário: Campos created_at e updated_at são preenchidos automaticamente
    Quando eu crio uma nova empresa
    Então os campos "created_at" e "updated_at" são iguais ao timestamp atual
    E após uma atualização, o campo "updated_at" é alterado