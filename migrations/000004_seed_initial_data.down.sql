-- Reverte seed: remove apenas os registros inseridos pelo up, não altera schema

DELETE FROM users WHERE email IN (
    'master@techhub.com.br',
    'admin@techhub.com.br',
    'manager@techhub.com.br',
    'admin.sp@techhub.com.br',
    'manager.sp@techhub.com.br',
    'user.sp@techhub.com.br'
);

DELETE FROM companies WHERE id IN (
    '00000000-0000-0000-0000-000000000002',
    '00000000-0000-0000-0000-000000000001'
);
