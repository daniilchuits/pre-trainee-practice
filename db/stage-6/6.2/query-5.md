### I need to select author_name and the revenue for his/her books
I will start from 'authors', left join (idk may be there are authors without book or revenue) 'books' on b.author_id and than left join 'order_items' to get SUM(qty*unit_price). Also need to group by author_name and add order by revenue_cents desc, author asc on ties, and aliases as well.

Result:
```
     author      | revenue_cents
-----------------+---------------
 J.R.R. Tolkein  |          9500
 George Orwell   |          8950
 Agatha Christie |          3350
 Jane Austen     |          1100
```