# Feature: <Nome da Feature>

> Status: `draft` | `approved` | `implemented`
> Autor: <nome>  ·  Data: <YYYY-MM-DD>

## Objetivo
<O que esta feature entrega e por quê. 2-4 frases. Foco em valor de negócio.>

## User Stories
- Como **<papel>**, quero **<ação>** para **<benefício>**.
- Como **<papel>**, quero **<ação>** para **<benefício>**.

## Escopo
**Inclui:** <itens dentro do escopo>
**Não inclui:** <itens fora do escopo / próximas iterações>

## Modelos de Dados
Contratos formais em `data/_models/`. Resumo:

| Entidade | Schema | Descrição |
|----------|--------|-----------|
| `<Entidade>` | `data/_models/<entidade>.schema.json` | <resumo> |

## Regras de Negócio
- **RN01**: <regra>.
- **RN02**: <regra>.
- **RN03**: <regra condicional — se X então Y>.

## Validações Técnicas
- `<campo>`: <tipo/formato/restrição> (ex: CNPJ 14 dígitos, dígitos verificadores válidos, único).
- Senha: hash bcrypt, nunca retornada em response.
- Datas `created_at`/`updated_at`: gerenciadas pelo banco.

## Regras de Acesso (AuthZ)
| Endpoint | Método | Auth | Papéis permitidos |
|----------|--------|------|-------------------|
| `/<rota>` | `POST` | público / JWT | `master`, `admin`, ... |

## Contratos de API
- `POST /<rota>` → `201` `<EntidadeResponse>` · `409` conflito · `422` validação.
- Erros no formato `pkg/httputil` / `pkg/apperrors`.

## Critérios de Aceitação
> Cada item deve mapear para ≥1 cenário em `acceptance.feature`.

- [ ] <critério verificável e binário>.
- [ ] <critério de caminho de erro — duplicidade, validação>.
- [ ] <critério de AuthZ — papel sem permissão recebe 403>.
- [ ] Registros possuem `active`, `created_at`, `updated_at`.
- [ ] Soft delete (`active=false`) não remove fisicamente.

## Dependências / Riscos
- <feature anterior, migração, flag>. Ver `AGENTS.MD` §6 (retrocompat) e §5 (feature flag).
