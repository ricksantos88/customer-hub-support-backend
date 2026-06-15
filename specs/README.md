# Spec-Driven Development (SDD)

Padrão obrigatório para toda feature deste backend. Spec **antes** do código (ver `AGENTS.MD` §7).

## Fluxo

```
1. Criar pasta da feature        -> specs/NN-feature_<slug>/
2. Escrever spec.md              -> objetivo, user stories, regras, critérios de aceite
3. Escrever acceptance.feature   -> cenários Gherkin (pt-BR), referenciam data/*.json
4. Definir modelos de dados      -> data/_models/*.schema.json (JSON Schema, contrato)
5. Criar massa de teste          -> data/*.json (payloads válidos/ inválidos)
6. TDD + implementação           -> ver AGENTS.MD §4
```

A spec é **fonte da verdade**. Código que diverge da spec é bug.

## Estrutura de uma feature

```
specs/
  NN-feature_<slug>/
    spec.md                       # narrativa + regras + critérios de aceite
    acceptance.feature            # cenários Gherkin executáveis (BDD)
    data/
      _models/                    # contratos de dados (JSON Schema draft 2020-12)
        <entidade>.schema.json
      <caso>.json                 # massa de teste citada nos cenários
```

- `NN` = ordem sequencial (`01`, `02`, ...).
- `<slug>` = snake_case curto em pt-BR.
- Nomes de **campos/JSON** seguem o domínio (pt-BR onde o negócio exige). **Código Go** sempre em inglês (`AGENTS.MD` §10).

## Modelos de dados (`data/_models/*.schema.json`)

Cada entidade da feature tem um **JSON Schema** que define o contrato:

- `required`, tipos, `enum`, `format`, `pattern`, ranges.
- É o que os cenários validam e o que a massa de teste (`data/*.json`) deve satisfazer (ou violar, de propósito, em casos negativos).
- Serve de base para validação (`go-playground/validator`) e doc de API (`swaggor`).

## Critérios de aceite

- Vivem em `spec.md` como checklist (`- [ ]`).
- Todo critério **deve** ter ao menos 1 cenário em `acceptance.feature`.
- Revisão dupla valida cobertura critério ↔ cenário ↔ teste (`AGENTS.MD` §5).

## Começar uma feature nova

Copie o template:

```bash
cp -r specs/_template specs/NN-feature_<slug>
```

Preencha todos os `<...>` e remova comentários `# TODO`.