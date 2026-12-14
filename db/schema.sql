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

CREATE TABLE IF NOT EXISTS orders(
    id SERIAL PRIMARY KEY,
    customer_id INT,
    created_at TIMESTAMPTZ,

    CONSTRAINT nn_customer_id_orders CHECK (customer_id IS NOT NULL),
    CONSTRAINT fk_customer_id_orders FOREIGN KEY (customer_id)
        REFERENCES customers(id) ON DELETE CASCADE,
    CONSTRAINT nn_created_at_orders CHECK (created_at IS NOT NULL)
);

CREATE TABLE IF NOT EXISTS order_items(
    order_id INT,
    book_id INT,
    qty INT,
    unit_price_cents INT,

    CONSTRAINT pk_order_items PRIMARY KEY (order_id, book_id),
    CONSTRAINT nn_order_id_order_items CHECK (order_id IS NOT NULL),
    CONSTRAINT fk_order_id_order_items FOREIGN KEY (order_id)
        REFERENCES orders(id) ON DELETE CASCADE,
    CONSTRAINT nn_book_id_order_items CHECK (book_id IS NOT NULL),
    CONSTRAINT fk_book_id_order_items FOREIGN KEY (book_id)
        REFERENCES books(id) ON DELETE CASCADE,
    CONSTRAINT nn_qty_order_items CHECK (qty IS NOT NULL),
    CONSTRAINT valid_qty_order_items CHECK (qty > 0),
    CONSTRAINT nn_unit_price_cents_order_items CHECK (unit_price_cents IS NOT NULL),
    CONSTRAINT valid_unit_price_cents_order_items CHECK (unit_price_cents >= 0)
);

CREATE INDEX IF NOT EXISTS idx_genre_books
    ON books(genre);

CREATE INDEX IF NOT EXISTS idx_author_id_books
    ON books(author_id);

CREATE INDEX IF NOT EXISTS idx_created_at_orders
    ON orders(created_at);

CREATE INDEX IF NOT EXISTS idx_customer_id_orders
    ON orders(customer_id);

CREATE INDEX IF NOT EXISTS idx_book_id_order_items
    ON order_items(book_id);