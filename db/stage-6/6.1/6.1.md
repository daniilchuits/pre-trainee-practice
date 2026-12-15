### Command to start the container in detached mod
```powerShell
docker run --name pre-pg -e POSTGRES_PASSWORD=secret -e POSTGRES_USER=app `
    -e POSTGRES_DB=bookstore -p 5432:5432 -d postgres:16
```

### Command to use schema.sql
Need to use cmd, cause '<' is not supported by power shell
```powerShell
cmd /c "docker exec -i pre-pg psql -U app -d bookstore < ./db/schema.sql"
```

### Command to use seed.sql
```powerShell
cmd /c "docker exec -i pre-pg psql -U app -d bookstore < ./db/seed.sql"
```

Valid results
```powerShell
bookstore= select count(*) from books;
 count
-------
     8
(1 row)

bookstore= SELECT COUNT(*) FROM orders;
 count
-------
    10
(1 row)

bookstore= SELECT COUNT(*) FROM order_items;
 count
-------
    13
(1 row)
```

FK check:
```powerShell
bookstore= DELETE FROM authors WHERE id=1;

ERROR:  update or delete on table "authors" violates foreign key constraint "fk_author_id_books" on table "books"
DETAIL:  Key (id)=(1) is still referenced from table "books".
```