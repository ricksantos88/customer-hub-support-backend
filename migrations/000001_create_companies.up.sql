CREATE EXTENSION IF NOT EXISTS "pgcrypto";

CREATE TYPE company_type AS ENUM ('matriz', 'filial');

CREATE TABLE companies (
    id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    type                company_type NOT NULL,
    parent_company_id   UUID REFERENCES companies(id),
    cnpj                VARCHAR(14) NOT NULL UNIQUE,
    razao_social        VARCHAR(255) NOT NULL,
    nome_fantasia       VARCHAR(255),
    inscricao_estadual  VARCHAR(50),
    inscricao_municipal VARCHAR(50),
    email_contato       VARCHAR(255) NOT NULL,
    telefone            VARCHAR(20),
    address             JSONB NOT NULL DEFAULT '{}',
    active              BOOLEAN NOT NULL DEFAULT TRUE,
    created_at          TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at          TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_companies_cnpj       ON companies(cnpj);
CREATE INDEX idx_companies_active     ON companies(active);
CREATE INDEX idx_companies_parent_id  ON companies(parent_company_id);
