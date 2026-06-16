-- Feature 03 — companies, branches and N:N links. Additive only (AGENTS.md §5).

CREATE TABLE IF NOT EXISTS companies (
    id                     UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    legal_name             TEXT NOT NULL CHECK (char_length(legal_name) >= 3),
    trade_name             TEXT NULL,
    cnpj                   CHAR(14) NOT NULL,
    state_registration     TEXT NULL,
    municipal_registration TEXT NULL,
    nire                   TEXT NULL,
    foundation_date        DATE NULL,
    tax_regime             TEXT NOT NULL CHECK (tax_regime IN ('simples_nacional','lucro_presumido','lucro_real','mei')),
    legal_nature           TEXT NULL,
    company_size           TEXT NULL CHECK (company_size IS NULL OR company_size IN ('mei','me','epp','demais')),
    primary_cnae           CHAR(7) NOT NULL,
    secondary_cnaes        TEXT[] NULL,
    share_capital          NUMERIC(15,2) NULL CHECK (share_capital IS NULL OR share_capital >= 0),
    registration_status    TEXT NOT NULL DEFAULT 'ativa' CHECK (registration_status IN ('ativa','suspensa','inapta','baixada','nula')),
    phone                  TEXT NULL,
    email                  CITEXT NULL,
    address                JSONB NOT NULL,
    active                 BOOLEAN NOT NULL DEFAULT true,
    created_by             UUID NOT NULL REFERENCES users(id),
    created_at             TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at             TIMESTAMPTZ NULL
);
-- Unique CNPJ only among active records (RN05).
CREATE UNIQUE INDEX IF NOT EXISTS uq_companies_cnpj_active ON companies(cnpj) WHERE active;
CREATE INDEX IF NOT EXISTS idx_companies_status ON companies(registration_status);
CREATE INDEX IF NOT EXISTS idx_companies_regime ON companies(tax_regime);
CREATE INDEX IF NOT EXISTS idx_companies_active ON companies(active);
CREATE INDEX IF NOT EXISTS idx_companies_city ON companies((address->>'city'));

CREATE TABLE IF NOT EXISTS branches (
    id                     UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    company_id             UUID NOT NULL REFERENCES companies(id),
    legal_name             TEXT NOT NULL CHECK (char_length(legal_name) >= 3),
    trade_name             TEXT NULL,
    cnpj                   CHAR(14) NOT NULL,
    state_registration     TEXT NULL,
    municipal_registration TEXT NULL,
    nire                   TEXT NULL,
    foundation_date        DATE NULL,
    tax_regime             TEXT NOT NULL CHECK (tax_regime IN ('simples_nacional','lucro_presumido','lucro_real','mei')),
    legal_nature           TEXT NULL,
    company_size           TEXT NULL CHECK (company_size IS NULL OR company_size IN ('mei','me','epp','demais')),
    primary_cnae           CHAR(7) NOT NULL,
    secondary_cnaes        TEXT[] NULL,
    share_capital          NUMERIC(15,2) NULL CHECK (share_capital IS NULL OR share_capital >= 0),
    registration_status    TEXT NOT NULL DEFAULT 'ativa' CHECK (registration_status IN ('ativa','suspensa','inapta','baixada','nula')),
    phone                  TEXT NULL,
    email                  CITEXT NULL,
    address                JSONB NOT NULL,
    active                 BOOLEAN NOT NULL DEFAULT true,
    created_by             UUID NOT NULL REFERENCES users(id),
    created_at             TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at             TIMESTAMPTZ NULL
);
CREATE INDEX IF NOT EXISTS idx_branches_company_id ON branches(company_id);
CREATE UNIQUE INDEX IF NOT EXISTS uq_branches_cnpj_active ON branches(cnpj) WHERE active;
CREATE INDEX IF NOT EXISTS idx_branches_active ON branches(active);

CREATE TABLE IF NOT EXISTS user_companies (
    id         UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id    UUID NOT NULL REFERENCES users(id),
    company_id UUID NULL REFERENCES companies(id),
    branch_id  UUID NULL REFERENCES branches(id),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT user_companies_target CHECK (company_id IS NOT NULL OR branch_id IS NOT NULL),
    CONSTRAINT uq_user_companies UNIQUE (user_id, company_id, branch_id)
);
CREATE INDEX IF NOT EXISTS idx_user_companies_user ON user_companies(user_id);

CREATE TABLE IF NOT EXISTS client_companies (
    id         UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    client_id  UUID NOT NULL REFERENCES users(id),
    company_id UUID NULL REFERENCES companies(id),
    branch_id  UUID NULL REFERENCES branches(id),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT client_companies_target CHECK (company_id IS NOT NULL OR branch_id IS NOT NULL),
    CONSTRAINT uq_client_companies UNIQUE (client_id, company_id, branch_id)
);
CREATE INDEX IF NOT EXISTS idx_client_companies_client ON client_companies(client_id);
