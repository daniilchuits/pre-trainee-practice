CREATE TABLE IF NOT EXISTS authors(
    id SERIAL PRIMARY KEY,
    name TEXT,
    CONSTRAINT nn_name_authors CHECK (name IS NOT NULL)
);

CREATE TABLE IF NOT EXISTS books(
    id SERIAL PRIMARY KEY,
    author_id INT,
    title TEXT,
    year INT,
    genre TEXT,
    price_cents INT,
    stock INT,


);