# Feature 03: Seed de Dados via Migration

## Objetivo

Popular o banco de dados com dados determinísticos de desenvolvimento/teste via migration SQL, criando uma estrutura mínima funcional com duas empresas (uma matriz e uma filial) e usuários com todos os roles disponíveis, vinculados às respectivas empresas. Esses dados permitem testar os endpoints das Features 01 e 02 sem depender do fluxo manual de cadastro.

## Escopo

- Uma migration `seed` idempotente (usa `ON CONFLICT DO NOTHING` ou `INSERT ... WHERE NOT EXISTS`).
- Dois UUIDs fixos para as empresas (definidos estaticamente para facilitar testes e referências cruzadas).
- Seis usuários distribuídos entre as duas empresas, cobrindo todos os roles.
- Senhas armazenadas como bcrypt hash com custo 10; valor em texto claro documentado na spec e nos dados JSON.
- Nenhuma lógica de aplicação envolvida — tudo via SQL puro na migration.

## Estrutura de Dados

### Empresas

| Campo              | Matriz                          | Filial                          |
|--------------------|---------------------------------|---------------------------------|
| `id`               | `00000000-0000-0000-0000-000000000001` | `00000000-0000-0000-0000-000000000002` |
| `type`             | `matriz`                        | `filial`                        |
| `parent_company_id`| `NULL`                          | `00000000-0000-0000-0000-000000000001` |
| `cnpj`             | `11222333000181`                | `44555666000195`                |
| `razao_social`     | Tech Hub Matriz Ltda            | Tech Hub Filial São Paulo Ltda  |
| `nome_fantasia`    | Tech Hub                        | Tech Hub SP                     |
| `email_contato`    | contato@techhub.com.br          | sp@techhub.com.br               |
| `telefone`         | 1130001000                      | 1140002000                      |
| `inscricao_estadual`| 111111111111                   | 222222222222                    |
| `address`          | ver bloco JSON abaixo           | ver bloco JSON abaixo           |
| `active`           | `true`                          | `true`                          |

**Endereço — Matriz:**
```json
{
  "logradouro": "Av. Paulista",
  "numero": "1000",
  "complemento": "Andar 10",
  "bairro": "Bela Vista",
  "cidade": "São Paulo",
  "estado": "SP",
  "cep": "01310100"
}
```

**Endereço — Filial:**
```json
{
  "logradouro": "Rua Augusta",
  "numero": "500",
  "complemento": "",
  "bairro": "Consolação",
  "cidade": "São Paulo",
  "estado": "SP",
  "cep": "01305000"
}
```

---

### Usuários

| # | Email                        | Role          | Empresa   | Document (CPF)  | Senha (texto claro)  |
|---|------------------------------|---------------|-----------|-----------------|----------------------|
| 1 | master@techhub.com.br        | `master`      | Matriz    | `00000000001`   | `Master@123`         |
| 2 | admin@techhub.com.br         | `admin`       | Matriz    | `00000000002`   | `Admin@123`          |
| 3 | manager@techhub.com.br       | `manager`     | Matriz    | `00000000003`   | `Manager@123`        |
| 4 | admin.sp@techhub.com.br      | `admin`       | Filial    | `00000000004`   | `AdminSP@123`        |
| 5 | manager.sp@techhub.com.br    | `manager`     | Filial    | `00000000005`   | `ManagerSP@123`      |
| 6 | user.sp@techhub.com.br       | `single_user` | Filial    | `00000000006`   | `User@123`           |

> As senhas acima atendem ao requisito mínimo da Feature 01 (≥ 8 chars, maiúscula, número, símbolo).  
> Os CPFs são sintéticos (inválidos algoritmicamente) — usados apenas em ambiente de desenvolvimento.

---

## Regras da Migration

1. **Número**: `000004_seed_initial_data` (próxima após as três migrations de schema já existentes).
2. **Idempotente**: `INSERT INTO ... ON CONFLICT DO NOTHING` em todas as tabelas.
3. **Ordem de inserção**: companies (matriz primeiro, depois filial) → users.
4. **Down migration**: `DELETE FROM users WHERE email IN (...)` → `DELETE FROM companies WHERE id IN (...)`.  
   O `down` remove apenas os registros do seed, não a estrutura das tabelas.
5. **Hashes pré-computados**: os hashes bcrypt são gerados offline (custo 10) e embutidos diretamente no SQL — a migration não executa lógica de aplicação.

---

## Hashes bcrypt (custo 10)

| Senha            | Hash bcrypt                                                       |
|------------------|-------------------------------------------------------------------|
| `Master@123`     | gerado no momento da implementação via `htpasswd -bnBC 10 "" Master@123` ou equivalente Go |
| `Admin@123`      | idem |
| `Manager@123`    | idem |
| `AdminSP@123`    | idem |
| `ManagerSP@123`  | idem |
| `User@123`       | idem |

> O hash definitivo deve ser gerado por script auxiliar (`make seed-hash` ou similar) e inserido no SQL antes do commit. Ver [data/password_hashes.json](data/password_hashes.json).

---

## Arquivos da Feature

```
specs/03-feature_seed_dados/
├── spec.md                    ← este arquivo
├── acceptance.feature         ← cenários Gherkin
└── data/
    └── password_hashes.json   ← hashes pré-computados para referência
```

```
migrations/
├── 000004_seed_initial_data.up.sql
└── 000004_seed_initial_data.down.sql
```

---

## Critérios de Aceitação

- [ ] Após `migrate up`, as duas empresas existem com `active = true` e hierarquia correta (filial aponta para a matriz).
- [ ] Após `migrate up`, os seis usuários existem, cada um com `active = true` e `company_id` correto.
- [ ] O login via `POST /auth/login` funciona para cada um dos seis usuários com a senha documentada.
- [ ] O role de cada usuário é refletido corretamente nas respostas da API.
- [ ] A migration é idempotente: rodar `migrate up` duas vezes não duplica registros nem gera erro.
- [ ] A `down` migration remove apenas os registros do seed sem afetar schema.
- [ ] Nenhum registro do seed interfere com dados reais (UUIDs fixos facilmente identificáveis por prefixo `00000000-0000-0000-0000-`).
