FROM golang:1.24-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

# Копируем миграции в образ
COPY migrations/ ./migrations

RUN CGO_ENABLED=0 GOOS=linux go build -o main ./cmd/server

FROM alpine:latest

RUN apk --no-cache add ca-certificates

WORKDIR /app  # Изменили с /root на /app для консистентности

COPY --from=builder /app/main .
COPY --from=builder /app/migrations ./migrations  # Теперь migrations будет в /app/migrations

EXPOSE 8080

CMD ["./main"]