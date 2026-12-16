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