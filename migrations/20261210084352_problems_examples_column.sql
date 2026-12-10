-- +goose Up
ALTER TABLE problems
    ADD COLUMN examples JSONB NOT NULL DEFAULT '[]'::jsonb,
    ADD CONSTRAINT chk_problems_examples_is_array CHECK (jsonb_typeof(examples) = 'array');

-- +goose Down
ALTER TABLE problems
    DROP CONSTRAINT IF EXISTS chk_problems_examples_is_array,
    DROP COLUMN IF EXISTS examples;