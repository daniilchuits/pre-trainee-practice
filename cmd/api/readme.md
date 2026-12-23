If "API_KEY" is empty (in .env) and "APP_ENV" == "dev" (in .env) the auth middleware skips and the middleware Chain looks like rate_limit -> CORS -> logging -> recovery

Image size = 4906984 wich is 4.91MB

Creating docker image:
```powerShell
docker build -f ./cmd/api/Dockerfile -t bookstore-api:dev .
```

Run the container:
```powerShell
docker run --rm -p 8080:8080 -e APP_ENV=dev bookstore-api:dev
```