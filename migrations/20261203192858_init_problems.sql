-- +goose Up
CREATE TYPE available_languages AS ENUM (
    'go', 'py', 'java', 'cpp', 'js', 'ts', 'csharp', 'kotlin', 'swift', 'rust'
);

CREATE TYPE problem_difficulty AS ENUM ('easy', 'medium', 'hard');

CREATE TYPE category AS ENUM (
    'array', 'hash_map', 'two_pointers', 'stack', 'binary_search',
    'sliding_window', 'linked_list', 'tree', 'trie', 'backtracking',
    'heap', 'graph', 'dynamic_programming_1d', 'bit_manipulation', 'math',
    'dynamic_programming_2d', 'advanced_graph', 'greedy', 'interval'
);

CREATE TABLE problems (
    id            UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    slug          VARCHAR(100) UNIQUE NOT NULL,
    name          VARCHAR(70)  UNIQUE NOT NULL,
    description   TEXT         NOT NULL,
    difficulty    problem_difficulty NOT NULL,
    categories    category[]   NOT NULL DEFAULT '{}',
    is_published  BOOLEAN      NOT NULL DEFAULT FALSE,
    created_at    TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    updated_at    TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_problems_difficulty ON problems (difficulty) WHERE is_published;
CREATE INDEX idx_problems_categories ON problems USING GIN (categories);

CREATE TABLE problem_languages (
    id               UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    problem_id       UUID NOT NULL REFERENCES problems (id) ON DELETE CASCADE,
    lang             available_languages NOT NULL,
    code_template    TEXT    NOT NULL DEFAULT '',
    tests_code       TEXT    NOT NULL,
    total_number     INTEGER NOT NULL CHECK (total_number > 0),
    time_limit_ms    INTEGER NOT NULL DEFAULT 2000 CHECK (time_limit_ms > 0),
    memory_limit_mb  INTEGER NOT NULL DEFAULT 256  CHECK (memory_limit_mb > 0),
    created_at       TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at       TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CONSTRAINT uq_problem_languages_problem_lang UNIQUE (problem_id, lang)
);

-- +goose Down
DROP TABLE IF EXISTS problem_languages;
DROP TABLE IF EXISTS problems;
DROP TYPE  IF EXISTS category;
DROP TYPE  IF EXISTS problem_difficulty;
DROP TYPE  IF EXISTS available_languages;