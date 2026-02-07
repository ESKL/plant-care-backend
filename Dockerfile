FROM golang:1.24-alpine AS builder

WORKDIR /app

# Устанавливаем swag для генерации документации
RUN go install github.com/swaggo/swag/cmd/swag@latest

COPY go.mod go.sum ./
RUN go mod download

COPY . .

# Генерируем Swagger документацию
RUN swag init -g cmd/server/main.go -o docs
# Копируем миграции в образ
COPY migrations/ ./migrations
COPY docs ./docs/

RUN CGO_ENABLED=0 GOOS=linux go build -o main ./cmd/server

FROM alpine:latest

RUN apk --no-cache add ca-certificates

WORKDIR /app

COPY --from=builder /app/main .
COPY --from=builder /app/migrations ./migrations

EXPOSE 8080

CMD ["./main"]