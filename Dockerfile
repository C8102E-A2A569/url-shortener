FROM golang:1.25-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /shortener ./cmd/shortener

FROM alpine:3.21

RUN apk --no-cache add ca-certificates

COPY --from=builder /shortener /shortener

EXPOSE 8080

ENTRYPOINT ["/shortener"]
