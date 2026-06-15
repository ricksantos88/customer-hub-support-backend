# language: pt

Funcionalidade: <Nome da Feature>
  Como <papel>
  Quero <ação>
  Para <benefício>

  Contexto: Estado base
    Dado que o banco de dados está limpo
    E que existe <pré-condição compartilhada>

  # --- Caminho feliz ---
  Cenário: <criar recurso com sucesso>
    Quando eu envio uma requisição POST para "/<rota>" com o payload "<caso_valido>.json"
    Então o status da resposta deve ser 201
    E a resposta deve conter "<campo.id>"
    E <asserção de regra de negócio>

  # --- Caminhos de erro ---
  Cenário: <conflito por duplicidade>
    Dado que já existe <recurso> com "<campo>" igual ao do payload
    Quando eu envio uma requisição POST para "/<rota>" com "<caso_valido>.json"
    Então o status deve ser 409
    E a mensagem de erro deve ser "<mensagem exata>"

  Cenário: <falha de validação>
    Quando eu envio uma requisição POST para "/<rota>" com o payload "<caso_invalido>.json"
    Então o status deve ser 422
    E a resposta deve conter um campo de erro "<campo>"

  # --- AuthZ ---
  Cenário: <papel sem permissão é bloqueado>
    Dado que estou autenticado como "<papel>"
    Quando eu envio uma requisição POST para "/<rota>"
    Então o status deve ser 403
    E a mensagem de erro deve ser "<mensagem exata>"

  # --- Auditoria ---
  Cenário: campos de auditoria são preenchidos
    Quando eu crio um novo <recurso>
    Então os campos "created_at" e "updated_at" são preenchidos
    E o campo "active" é true por padrão