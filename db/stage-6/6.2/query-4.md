### Here I need to select book_id, book_title and SUM(qty) for each book
So I will group by books.id, join order_items and order by copies desc, id asc. And of course I will add aliases. Need to group by book_id AND title. Also need not to join, but to left join cause 'emma' with 0 copies exists in the example. Also need to use COALESCE for copies cause emma has NULL copies not 0.

Result:
```
 id |            title             | copies
----+------------------------------+--------
  1 | 1984                         |      5
  2 | Animal Farm                  |      3
  5 | The Hobbit                   |      3
  7 | Murder on the Orient Express |      3
  6 | The Lord of the Rings        |      2
  3 | Pride and Prejudice          |      1
  8 | And Then There Were None     |      1
  4 | Emma                         |      0
```