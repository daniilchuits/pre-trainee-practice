SELECT
    o.created_at AS year_month,
    SUM(oi.qty*oi.unit_price_cents) AS revenue_cents
FROM order_items oi
JOIN orders o ON o.id=oi.order_id
GROUP BY o.created_at;