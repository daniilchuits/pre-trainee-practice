SELECT
    TO_CHAR(
        date_trunc('month', o.created_at AT TIME ZONE 'UTC'),
        'YYYY-MM'
    ) AS year_month,
    SUM(oi.qty*oi.unit_price_cents) AS revenue_cents
FROM order_items oi
JOIN orders o ON o.id=oi.order_id
GROUP BY year_month
ORDER BY year_month;

SELECT
    c.id AS customer_id,
    c.name AS name,
    SUM(oi.qty*oi.unit_price_cents) AS spend_cents
FROM customers c
JOIN orders o ON c.id= o.customer_id
JOIN order_items oi ON oi.order_id=o.id
GROUP BY c.id
ORDER BY spend_cents DESC, customer_id ASC;

SELECT 
    b.id,
    b.title
FROM books b
LEFT JOIN order_items oi ON b.id=oi.book_id
WHERE oi.order_id IS NULL;

SELECT 
    b.id AS id,
    b.title AS title,
    COALESCE(SUM(oi.qty), 0) AS copies
FROM books b
LEFT JOIN order_items oi ON b.id=oi.book_id
GROUP BY id, title
ORDER BY copies desc, id asc;

SELECT 
    a.name AS author,
    SUM(oi.qty*oi.unit_price_cents) AS revenue_cents
FROM authors a
LEFT JOIN books b ON a.id=b.author_id
LEFT JOIN order_items oi ON oi.book_id=b.id
GROUP BY author
ORDER BY revenue_cents desc, author asc;