### Here I need to select book_id, book_title and SUM(qty) for each book
So I will group by books.id, join order_items and order by copies desc, id asc. And of course I will add aliases.