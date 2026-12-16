### Here I need to select boos_id and book_title, but for book that was never ordered
I will defenetly need left join for books here.
Think I will left join books and order_items and reduce books that has order_id? Not sure how this will work
This actually worked :D

Result:
```
 id | title
----+-------
  4 | Emma
```