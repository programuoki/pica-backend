-- +goose Up
ALTER TABLE orders ADD COLUMN table_number TEXT;

-- +goose Down
ALTER TABLE orders DROP COLUMN table_number;