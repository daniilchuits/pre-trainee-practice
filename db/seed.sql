INSERT INTO authors (id, name) 
VALUES
    (1,'George Orwell'),
    (2,'Jane Austen'),
    (3,'J.R.R. Tolkein'),
    (4, 'Agatha Christie');

INSERT INTO books (
    id,
    author_id,
    title,
    year,
    genre,
    price_cents,
    stock
)
VALUES
    (1, 1, '1984', 1949, 'fiction', 1250, 10),
    (2, 1, 'Animal Farm', 1945, 'fiction', 900, 5),
    (3, 2, 'Pride and Prejudice', 1813, 'fiction', 1100, 8),
    (4, 2, 'Emma', 1815, 'fiction', 1000, 4),
    (5, 3, 'The Hobbit', 1937, 'fantasy', 1500, 20),
    (6, 3, 'The Lord of the Rings', 1954, 'fantasy', 2500, 7),
    (7, 4, 'Murder on the Orient Express', 1934, 'mystery', 850, 12),
    (8, 4, 'And Then There Were None', 1939, 'mystery', 800, 6);

INSERT INTO customers (id, name, email)
VALUES
    (1, 'Alice', alice@example.com),
    (2, 'Bob', bob@example.com),
    (3, 'Carol', carol@example.com),
    (4, 'Dave', dave@example.com),
    (5, 'Eve', eve@example.com);