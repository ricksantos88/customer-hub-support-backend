-- Reverts feature 01 base objects (dev only — never drops data in production).
DROP TABLE IF EXISTS health_check;
-- Extensions are left in place: other migrations depend on them and dropping
-- shared extensions is unsafe outside a clean dev reset.
