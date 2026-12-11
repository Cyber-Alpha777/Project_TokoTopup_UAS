# ---- build ----
FROM golang:1.26-alpine AS build
WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/api  ./cmd/api \
 && CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/seed ./cmd/seed

# goose untuk migrasi (hanya driver postgres supaya build cepat)
RUN CGO_ENABLED=0 GOBIN=/out go install \
    -tags='no_clickhouse no_libsql no_mssql no_mysql no_sqlite3 no_vertica no_ydb' \
    github.com/pressly/goose/v3/cmd/goose@v3.26.0

# ---- runtime ----
FROM alpine:3.21
RUN apk add --no-cache ca-certificates tzdata \
 && adduser -D -u 10001 app
WORKDIR /app

COPY --from=build /out/api /out/seed /out/goose /app/
COPY migrations /app/migrations

# dipanggil Fly sebelum versi baru dijalankan (release_command)
RUN printf '#!/bin/sh\nset -e\nexport GOOSE_DRIVER=postgres\nexport GOOSE_DBSTRING="$DATABASE_URL"\nexec /app/goose -dir /app/migrations up\n' > /app/migrate.sh \
 && chmod +x /app/migrate.sh

USER app
EXPOSE 8080
CMD ["/app/api"]