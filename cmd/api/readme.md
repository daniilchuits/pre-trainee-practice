If "API_KEY" is empty (in .env) and "APP_ENV" == "dev" (in .env) the auth middleware skips and the middleware Chain looks like rate_limit -> CORS -> logging -> recovery

Image size = 4906984 wich is 4.91MB

Creating docker image:
```powerShell
docker build -f ./cmd/api/Dockerfile -t bookstore-api:dev .
```

Checking size:
```powerShell
PS C:\Users\danil\pre-trainee-practice> docker images bookstore-api:dev
                                                                                                    i Info →   U  In Use
IMAGE               ID             DISK USAGE   CONTENT SIZE   EXTRA
bookstore-api:dev   f34f0e0d370b       21.7MB         4.91MB
```

History:
```powerShell
PS C:\Users\danil\pre-trainee-practice> docker history bookstore-api:dev
IMAGE          CREATED          CREATED BY                                      SIZE      COMMENT
f34f0e0d370b   10 minutes ago   ENTRYPOINT ["./app"]                            0B        buildkit.dockerfile.v0
<missing>      10 minutes ago   EXPOSE [8080/tcp]                               0B        buildkit.dockerfile.v0
<missing>      10 minutes ago   COPY /src/out/api app # buildkit                11.3MB    buildkit.dockerfile.v0
<missing>      21 minutes ago   WORKDIR /my-image                               8.19kB    buildkit.dockerfile.v0
<missing>      N/A              bazel build //common:cacerts_debian12_amd64_…   319kB
<missing>      N/A              bazel build //common:os_release_debian12        16.4kB
<missing>      N/A              bazel build //static:nsswitch                   12.3kB
<missing>      N/A              bazel build //common:tmp                        8.19kB
<missing>      N/A              bazel build //common:group                      12.3kB
<missing>      N/A              bazel build //common:home                       16.4kB
<missing>      N/A              bazel build //common:passwd                     12.3kB
<missing>      N/A              bazel build //common:rootfs                     4.1kB
<missing>      N/A              bazel build @bookworm//media-types/amd64:dat…   152kB
<missing>      N/A              bazel build @bookworm//tzdata/amd64:data_sta…   4.24MB
<missing>      N/A              bazel build @bookworm//netbase/amd64:data_st…   86kB
<missing>      N/A              bazel build @bookworm//base-files/amd64:data…   582kB
```

Run the container:
```powerShell
docker run --rm -p 8080:8080 -e APP_ENV=dev bookstore-api:dev
```

After `docker compose up --build` did `POST /api/books`, it returned book with id == 9. Did `docker compose down` and then `docker compose up`. After this commands did `GET /api/books/9` and it returned my book from POST request