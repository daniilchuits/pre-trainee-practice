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

    CONSTRAINT nn_author_id_books CHECK (author_id IS NOT NULL),
    CONSTRAINT fk_author_id_books FOREIGN KEY (author_id)
        REFERENCES authors(id) ON DELETE CASCADE,
    CONSTRAINT nn_title_books CHECK (title IS NOT NULL),
    CONSTRAINT nn_year_books CHECK (year IS NOT NULL),
    CONSTRAINT valid_year_books CHECK (year >= 1000 AND year <= 2100),
    CONSTRAINT nn_genre_books CHECK (genre IS NOT NULL),
    CONSTRAINT nn_price_cents_books CHECK (price_cents IS NOT NULL),
    CONSTRAINT valid_price_cetns_books CHECK (price_cents >= 0),
    CONSTRAINT nn_stock_books CHECK (stock IS NOT NULL),
    CONSTRAINT valid_stock_books CHECK (stock >= 0),
    CONSTRAINT uq_author_id_title_books UNIQUE (author_id, title)
);

CREATE TABLE IF NOT EXISTS customers(
    id SERIAL PRIMARY KEY,
    name TEXT,
    email TEXT,

    CONSTRAINT nn_name_customers CHECK (name IS NOT NULL),
    CONSTRAINT nn_email_customers CHECK (email IS NOT NULL),
    CONSTRAINT uq_email_customers UNIQUE (email)
);