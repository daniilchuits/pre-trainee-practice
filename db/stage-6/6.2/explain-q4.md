### I need to EXPLAIN Q4 without order_items(book_id) idx and with it
So I need to do drop index 'idx_book_id_order_items' and `EXPLAIN Q4`, than add index for order_items(book_id) and do `EXPLAIN Q4` as well

Without index:
```
bookstore=# drop index idx_book_id_order_items;

bookstore=# explain SELECT
    b.id AS id,
    b.title AS title,
    COALESCE(SUM(oi.qty), 0) AS copies
FROM books b
LEFT JOIN order_items oi ON b.id=oi.book_id
GROUP BY id, title
ORDER BY copies desc, id asc;
                                     QUERY PLAN
------------------------------------------------------------------------------------
 Sort  (cost=110.21..112.01 rows=720 width=44)
   Sort Key: (COALESCE(sum(oi.qty), '0'::bigint)) DESC, b.id
   ->  HashAggregate  (cost=68.84..76.04 rows=720 width=44)
         Group Key: b.id
         ->  Hash Right Join  (cost=26.20..59.59 rows=1850 width=40)
               Hash Cond: (oi.book_id = b.id)
               ->  Seq Scan on order_items oi  (cost=0.00..28.50 rows=1850 width=8)
               ->  Hash  (cost=17.20..17.20 rows=720 width=36)
                     ->  Seq Scan on books b  (cost=0.00..17.20 rows=720 width=36)
```

With index:
```
CREATE INDEX IF NOT EXISTS idx_book_id_order_items
    ON order_items(book_id);

bookstore=# explain SELECT
    b.id AS id,
    b.title AS title,
    COALESCE(SUM(oi.qty), 0) AS copies
FROM books b
LEFT JOIN order_items oi ON b.id=oi.book_id
GROUP BY id, title
ORDER BY copies desc, id asc;
                                      QUERY PLAN
---------------------------------------------------------------------------------------
 Sort  (cost=66.29..68.09 rows=720 width=44)
   Sort Key: (COALESCE(sum(oi.qty), '0'::bigint)) DESC, b.id
   ->  HashAggregate  (cost=24.92..32.12 rows=720 width=44)
         Group Key: b.id
         ->  Hash Left Join  (cost=1.29..21.32 rows=720 width=40)
               Hash Cond: (b.id = oi.book_id)
               ->  Seq Scan on books b  (cost=0.00..17.20 rows=720 width=36)
               ->  Hash  (cost=1.13..1.13 rows=13 width=8)
                     ->  Seq Scan on order_items oi  (cost=0.00..1.13 rows=13 width=8)
(9 rows)
```

Creating index doesn't garantee its usage. On small tables or queries that will scan lots of data, postgresql's query planner can use Seq Scan even if there is a suitable index for the query. We can check it on example of my code. Even with the existed index, explain shows that on postgres' planner opinion it will be cheaper to scan all rows in the table than to access the index.