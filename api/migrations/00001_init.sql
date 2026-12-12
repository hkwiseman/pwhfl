-- First migration. It intentionally makes no schema changes: it exists so
-- the migration pipeline (goose, the startup hook and CI) is proven to work
-- before PWH-4 adds the first real tables.

-- +goose Up
SELECT 1;

-- +goose Down
SELECT 1;
