-- Seed: empresas e usuários iniciais para desenvolvimento/testes
-- Idempotente via ON CONFLICT DO NOTHING

-- Matriz
INSERT INTO companies (
    id,
    type,
    parent_company_id,
    cnpj,
    razao_social,
    nome_fantasia,
    inscricao_estadual,
    email_contato,
    telefone,
    address,
    active
) VALUES (
    '00000000-0000-0000-0000-000000000001',
    'matriz',
    NULL,
    '11222333000181',
    'Tech Hub Matriz Ltda',
    'Tech Hub',
    '111111111111',
    'contato@techhub.com.br',
    '1130001000',
    '{"logradouro":"Av. Paulista","numero":"1000","complemento":"Andar 10","bairro":"Bela Vista","cidade":"São Paulo","estado":"SP","cep":"01310100"}',
    true
) ON CONFLICT (id) DO NOTHING;

-- Filial (depende da matriz acima)
INSERT INTO companies (
    id,
    type,
    parent_company_id,
    cnpj,
    razao_social,
    nome_fantasia,
    inscricao_estadual,
    email_contato,
    telefone,
    address,
    active
) VALUES (
    '00000000-0000-0000-0000-000000000002',
    'filial',
    '00000000-0000-0000-0000-000000000001',
    '44555666000195',
    'Tech Hub Filial São Paulo Ltda',
    'Tech Hub SP',
    '222222222222',
    'sp@techhub.com.br',
    '1140002000',
    '{"logradouro":"Rua Augusta","numero":"500","complemento":"","bairro":"Consolação","cidade":"São Paulo","estado":"SP","cep":"01305000"}',
    true
) ON CONFLICT (id) DO NOTHING;

-- Usuários da Matriz
INSERT INTO users (email, document, password_hash, role, company_id, active) VALUES
    ('master@techhub.com.br',  '00000000001', '$2a$10$QyngIM7GcGRJiDXRbyNx0.gdeniuusb5kropFPTzuV.3f.NhfR0F6', 'master',      '00000000-0000-0000-0000-000000000001', true),
    ('admin@techhub.com.br',   '00000000002', '$2a$10$piW.SXEEaQVxrv5TRYaWA.kzosTP1S6gRhV9b8IhKAERc/E..04xG', 'admin',       '00000000-0000-0000-0000-000000000001', true),
    ('manager@techhub.com.br', '00000000003', '$2a$10$8BFTpdinN3NSM8Tm23drweoX8fbz27VeNENBT7v6JFgBhKIGUJT6G', 'manager',     '00000000-0000-0000-0000-000000000001', true)
ON CONFLICT (email) DO NOTHING;

-- Usuários da Filial
INSERT INTO users (email, document, password_hash, role, company_id, active) VALUES
    ('admin.sp@techhub.com.br',   '00000000004', '$2a$10$QDw5LPWZ0HMI/Zb2Bjz8YeZi7ng3oyFx5UySCuAg02Pctil6DyPNu', 'admin',       '00000000-0000-0000-0000-000000000002', true),
    ('manager.sp@techhub.com.br', '00000000005', '$2a$10$zppI90uL9v5HUTLbHGnsf.ZQ61FbpGYHYMUN21n4sWyoHe/JmYq.K', 'manager',     '00000000-0000-0000-0000-000000000002', true),
    ('user.sp@techhub.com.br',    '00000000006', '$2a$10$9rJlHz2JczRcl8NdEaNnfeeelhQL.dR.PSRR1ZiDO3W20NCjwTx.m', 'single_user', '00000000-0000-0000-0000-000000000002', true)
ON CONFLICT (email) DO NOTHING;
