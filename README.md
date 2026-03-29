# URL Shortener

Сервис для сокращения ссылок на Go. Короткий код — 10 символов из `[a-zA-Z0-9_]`.

## Запуск

Тип хранилища задаётся параметром `--storage` при запуске.

**In-memory**

```
go run ./cmd/shortener --storage=memory
```

**PostgreSQL**

```
go run ./cmd/shortener --storage=postgres \
  --database-dsn="postgres://postgres:postgres@localhost:5432/shortener?sslmode=disable"
```

**Docker-образ**

```
docker build -t url-shortener .

# in-memory
docker run -p 8080:8080 url-shortener --storage=memory

# PostgreSQL
docker run -p 8080:8080 url-shortener --storage=postgres \
  --database-dsn="postgres://postgres:postgres@host.docker.internal:5432/shortener?sslmode=disable"
```

## Конфигурация

| Флаг             | Env            | По умолчанию            |
|------------------|----------------|-------------------------|
| `--storage`      | `STORAGE_TYPE` | `memory`                |
| `--database-dsn` | `DATABASE_DSN` | —                       |
| `--port`         | `PORT`         | `8080`                  |
| `--base-url`     | `BASE_URL`     | `http://localhost:8080` |

## API

**Создать короткую ссылку**

```
curl -X POST http://localhost:8080/api/shorten \
  -H "Content-Type: application/json" \
  -d "{\"url\":\"https://example.com/some/long/path\"}"
```

```json
{"short_url":"http://localhost:8080/VV3JU7Gxgt"}
```

**Перейти по короткой ссылке**

```
curl -i http://localhost:8080/VV3JU7Gxgt
```

```
HTTP/1.1 302 Found
Location: https://example.com/some/long/path
```

Один и тот же URL всегда возвращает один и тот же код.

## Тесты

```
go test ./...
```
