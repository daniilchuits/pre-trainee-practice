CREATE TABLE IF NOT EXISTS authors(
    id SERIAL PRIMARY KEY,
    name TEXT,
    CONSTRAINT nn_name_authors CHECK (name IS NOT NULL)
);