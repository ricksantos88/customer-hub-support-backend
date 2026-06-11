# Feature: Cadastros Iniciais

## Objetivo
Permitir o registro de empresas (matriz/filial) e usuários com diferentes níveis de acesso (roles), garantindo integridade referencial, validação de dados obrigatórios e rastreabilidade.

## User Stories
- Como **sistema**, quero registrar uma empresa e seu usuário manager primário através de um endpoint público `/registry` (sem autenticação) para facilitar a primeira configuração.
- Como **usuário autenticado** (master/admin), quero cadastrar novas empresas e usuários internamente (endpoints protegidos).
- Como **sistema**, quero garantir que uma filial sempre aponte para uma matriz existente e ativa.
- Como **auditor**, quero que todos os registros tenham campos `active`, `created_at` e `updated_at`.

## Regras de Negócio (Empresa)
- **Tipo**: `type` obrigatório (`matriz` ou `filial`).
- Se `filial`, o campo `parent_company_id` é obrigatório e deve referenciar uma empresa existente com `type = matriz` e `active = true`.
- Se `matriz`, `parent_company_id` deve ser `null`.
- Campos obrigatórios padrão brasileiro:
  - `cnpj` (14 dígitos, válido, único)
  - `razao_social`
  - `nome_fantasia` (opcional)
  - `inscricao_estadual` (opcional, mas se informada, validar formato)
  - `inscricao_municipal` (opcional)
  - `endereco` (logradouro, numero, complemento, bairro, cidade, estado, cep)
  - `telefone` (formato opcional, mas recomendado)
  - `email_contato`
- Campos de auditoria: `active` (default true), `created_at`, `updated_at`.

## Regras de Negócio (Usuário)
- **Roles** disponíveis:
  - `master` – superusuário, pode tudo (geralmente 1 por sistema, criado internamente).
  - `admin` – gerencia empresas e usuários de sua própria empresa (não pode criar matriz).
  - `manager` – gerencia recursos dentro da empresa, sem criar usuários.
  - `single_user` – acesso apenas a seus próprios dados.
- Campos obrigatórios:
  - `email` (único, válido)
  - `document` (CPF ou CNPJ; se CPF 11 dígitos, se CNPJ 14; único)
  - `password` (mínimo 8 caracteres, com letra maiúscula, número e símbolo)
  - `role` (deve ser um dos quatro valores)
  - `company_id` (chave estrangeira para empresa ativa)
  - `parent_user_id` (opcional – para indicar quem criou, usado internamente)
- Campos de auditoria: `active` (default true), `created_at`, `updated_at`.

## Regras de Acesso
- **Endpoint público `/registry`**:
  - Recebe empresa + usuário manager em um único payload.
  - Cria a empresa (matriz) e o usuário com role `manager` vinculado a ela.
  - Não exige autenticação.
  - Valida todos os campos e retorna 201 com dados criados (sem senha).
- **Endpoints internos** (requer token JWT com role `master` ou `admin`):
  - `POST /companies` – criar empresa.
  - `POST /users` – criar usuário (admin pode criar apenas para sua própria empresa).
  - Regras específicas:
    - `master` pode criar qualquer empresa/usuário.
    - `admin` pode criar filiais desde que pertençam à sua própria matriz; pode criar usuários com role `manager` ou `single_user` para sua empresa, nunca `admin` ou `master`.
    - `manager` e `single_user` não têm permissão de criação.

## Validações Técnicas
- CNPJ: deve ser válido (algoritmo de validação de dígitos verificadores) e único.
- CPF: quando `document` tiver 11 dígitos, aplicar validação de CPF.
- Email: formato RFC 5322.
- Senha: armazenada com hash (bcrypt).
- Datas: `created_at` e `updated_at` gerenciados automaticamente pelo banco.

## Critérios de Aceitação (Resumo)
- [ ] É possível registrar uma nova empresa (matriz) e seu manager via `/registry`.
- [ ] O endpoint `/registry` recusa CNPJ duplicado ou email já existente.
- [ ] Um admin autenticado pode criar uma filial para sua matriz.
- [ ] Um admin não pode criar outra matriz.
- [ ] Um admin não pode criar usuário com role `admin` ou `master`.
- [ ] Todos os registros possuem `active`, `created_at`, `updated_at`.
- [ ] Soft delete (desativar via `active=false`) não remove registros.