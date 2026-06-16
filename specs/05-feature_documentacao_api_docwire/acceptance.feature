# language: pt

Funcionalidade: Documentação OpenAPI da API com DocWire (modo annotations)
  Como desenvolvedor backend e consumidor da API
  Quero documentação OpenAPI 3.0 gerada a partir de annotations nos handlers
  Para navegar e testar os endpoints sem ler o código, com a doc evoluindo junto

  Contexto: Aplicação com DocWire configurado
    Dado que a aplicação está no ar em ambiente "development"
    E que o Engine do DocWire foi configurado com título, versão e o esquema de segurança "bearer"
    E que as annotations foram parseadas via "parser.ParseDir" sobre o diretório de handlers

  # --- UI e spec ---
  Cenário: Swagger UI é servida em /docwire/
    Quando eu envio uma requisição GET para "/docwire/"
    Então o status da resposta deve ser 200
    E o corpo deve ser a interface Swagger
    E deve listar os endpoints de "/v1" e os de saúde

  Cenário: Spec OpenAPI 3.0 é servida em /docwire/doc.json
    Quando eu envio uma requisição GET para "/docwire/doc.json"
    Então o status da resposta deve ser 200
    E o corpo deve ser um documento OpenAPI 3.0 válido
    E "info.version" deve estar preenchido
    E "components.securitySchemes" deve conter "bearer"

  # --- Modo annotations (e não programático) ---
  Cenário: A documentação é gerada apenas por annotations
    Dado o código-fonte do projeto
    Quando eu inspeciono a montagem da documentação
    Então deve existir chamada a "parser.ParseDir" e "adapters.Load"
    E não deve existir nenhuma chamada ao modo programático ("engine.AddRoute", "WithResponse", "WithRequestBody")

  Cenário: Todo handler exposto possui annotations mínimas
    Dado a lista de handlers expostos em "/v1" e saúde
    Quando eu verifico os doc-comments de cada handler
    Então cada handler deve ter a tag "@Route"
    E cada handler deve ter "@Summary", "@Tags" e ao menos um "@Response"

  # --- Segurança declarada ---
  Cenário: Endpoint autenticado exige bearer na spec
    Quando eu consulto a operação "POST /v1/companies" na spec
    Então a operação deve declarar segurança "bearer"

  Cenário: Endpoint público não exige segurança na spec
    Quando eu consulto a operação "POST /v1/auth/login" na spec
    Então a operação não deve declarar nenhum esquema de segurança

  # --- Resolver completo ---
  Cenário: TypeName sem resolver falha no boot
    Dado um "@Response" que referencia um TypeName sem entrada no responseResolver
    Quando eu inicio a aplicação
    Então o boot deve falhar com erro indicando o TypeName não resolvido

  # --- Segurança de dados ---
  Cenário: A spec não expõe dados sensíveis
    Quando eu envio uma requisição GET para "/docwire/doc.json"
    Então o documento não deve conter o campo "password"
    E nenhum "example" deve conter senha, token ou segredo

  # --- Exposição controlada em produção ---
  Cenário: Docs desabilitadas em produção retornam 404
    Dado que a aplicação está em ambiente "production" com "DOCS_ENABLED=false"
    Quando eu envio uma requisição GET para "/docwire/"
    Então o status da resposta deve ser 404

  # --- Erros documentados ---
  Cenário: Respostas de erro são documentadas com ErrorResponse
    Quando eu consulto a operação "POST /v1/companies" na spec
    Então devem existir respostas "422" e "409" referenciando o schema de erro padronizado
