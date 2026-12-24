FROM golang:1.27.1-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o ./out/api ./cmd/api

FROM gcr.io/distroless/static-debian12:nonroot
WORKDIR /my-image
COPY --from=build /src/out/api app
EXPOSE 8080
ENTRYPOINT [ "./app" ]