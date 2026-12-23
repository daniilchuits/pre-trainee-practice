A — Custom network
```yaml
  network:
    bookstore:
        driver: bridge
```
### Result:
Created bridged network and added both db-service and api-service to it. They both communicate with each other. Api can be found on `localhost:8080` (did a GET `localhost:8080/api/books/9` request, 9 because before `docker compose up --build` did a POST `localhost:8080/api/book` and the response book had an id==9). So I added bridge-network, connected api and db to it and forwarded api's port 8080 and they both can communicate with each other and I still can use `localhost:8080`

---
