-- Reverts the master seed (dev only). Removes ONLY the two seeded masters by
-- email; never touches other users (RN07, AGENTS.md §5).
DELETE FROM users
WHERE email IN ('wendel@gwtech.com', 'gedalias@gwtech.com')
  AND role = 'master';
