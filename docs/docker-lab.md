A — Custom network
```yaml
  network:
    bookstore:
        driver: bridge
```
### Result:
Created bridged network and added both db-service and api-service to it. They both communicate with each other. Api can be found on `localhost:8080` (did a GET `localhost:8080/api/books/9` request, 9 because before `docker compose up --build` did a POST `localhost:8080/api/book` and the response book had an id==9). So I added bridge-network, connected api and db to it and forwarded api's port 8080 and they both can communicate with each other and I still can use `localhost:8080`

---
B — Bind mount for local SQL (dev)
Tried first:
```dockerfile
RUN ls -la /src
```
in dockerfile. But distroless does not have `ls` in it.
So now I understand why it is written "Add a profile devsql"
Yes, I added a profile, mounted the volume and I can read `/sql` in the container

Comand to compose:
```powerShell
docker compose --profile devsql up --build -d
```
Profile will not start without it's manual launch

Then I can inspect into api-devsql since its image is alpine
```powerShell
docker compose exec api-devsql ls /sql
01-schema.sql  02-seed.sql    queries.sql    stage-6
```