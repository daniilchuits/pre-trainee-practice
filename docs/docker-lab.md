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

### Result:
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

---
C — Two API replicas, one DB

Need to add proxy to `docker-compose.yaml` cause 2 api-services can not listen one port on host.
So remove "8080:8080" port from api and add it to proxy. Now proxy is listening "80" in container, and "8080" outside.
Also I mustn't forget the `depends_on: - api` in `docker-compose.yaml`, cause api works after postgres is healthy, so the final chain must end in proxy.
For a some time nginx wasn't connecting with api, but after `docker compose logs nginx` I understood that nginx doesn't know `api` at all. "nginx: [emerg] host not found in upstream "api:8080" in /etc/nginx/nginx.conf:5". So I understood the problem was with bridge-network, I just forgot about adding proxy to bridge-bookstore network.
After this the server successfully started.

Edit `/healthz` handler, so it outputs the hostname, then did `docker compose up --build --scale api=2 -d`. And after requesting `GET localhost:8080/healthz`, received to responses with diffent hostnames:
```
44e0b7dd2ec6
{
    "status": "ok"
}

and 

13c25fb67c1f
{
    "status": "ok"
}
```
So there are 2 replicas of api-service

---
### `docker network inspect pre-trainee-practice_bookstore`
Result:
```powerShell
"Containers":{
    "<id>":{
        "Name": "pre-trainee-practice-api-2",
        ...
    },
    "<id>":{
        "Name": "pre-trainee-practice-db-1",
        ...
    },
        "<id>":{
        "Name": "pre-trainee-practice-api-1",
        ...
    },
        "<id>":{
        "Name": "pre-trainee-practice-proxy-1",
        ...
    },
}
```
---

### Stopping conteiners using `docker compose down` will not delete PostgreSQL data, since it is stored in named volume. If I would like to delete postgres' data, I need to use `docker compose down -v`. If I would like to edit bind mount volume - I need to edit it locally, no need in rebuilding image if it uses bind mount (if you use `COPY` in dockerfile - you need to rebuild image).

---
### Hint 1 — direction. docker compose exec api wget -qO- http://127.0.0.1:8080/healthz tests the container itself. From another container use http://api:8080.

Result:
    distroless-image doesn't have wget at all, it also doesn't have curl so I cann't test it by requesting from api-container to `wget /healthz`.
    Proove that distroless doesnt have `wget` and `curl`:
```powerShell
    PS C:\Users\danil\pre-trainee-practice> docker compose exec api wget --version
    OCI runtime exec failed: exec failed: unable to start container process: exec: "wget": executable file not found in $PATH

    PS C:\Users\danil\pre-trainee-practice> docker compose exec api curl --version
    OCI runtime exec failed: exec failed: unable to start container process: exec: "curl": executable file not found in $PATH
```
But I can definetely use POSTMAN or simple browser to make a request to `localhost:8080/healthz`

---
### Hint 2 — structure. For scale without a proxy, do not publish 8080:8080. Use docker compose exec on each container id.
### Hint 3 — pitfall. --scale api=2 with a published port fails with “port is already allocated”. That error is your cue to stop publishing on the API service.

Result:
So I ran compose with `docker compose up --scale api=2 --build -d`and there it should be two api containers. I can check it using `docker ps` (`docker compose ps` doesn't show a container's id)
```powerShell
44e0b7dd2ec6   pre-trainee-practice-api   "./app"                  9 hours ago    Up 9 hours             8080/tcp                                  pre-trainee-practice-api-1
13c25fb67c1f   pre-trainee-practice-api   "./app"                  9 hours ago    Up 9 hours             8080/tcp                                  pre-trainee-practice-api-2
```
So I hanve two different api containers: `pre-trainee-practice-api-1` and `pre-trainee-practice-api-2`

---
### Hint 4 — almost there. Nginx upstream api:8080 uses Compose’s embedded DNS which round-robins the service name when scaled. A one-file nginx config bind-mounted is enough.

Result:
`nginx.conf` uses `server api:8080` to use two `api` containers with port `8080:8080`