FROM golang:1.25-alpine AS builder

WORKDIR /app

# Устанавливаем необходимые утилиты
RUN apk add --no-cache git

# Копируем go.mod и go.sum
COPY go.mod go.sum ./
RUN go mod download

# Копируем исходный код
COPY . .

# Собираем приложение
RUN go build -o app ./cmd/app

# Финальный образ
FROM alpine:latest

WORKDIR /app

# Устанавливаем ca-certificates и утилиты для миграций
RUN apk --no-cache add ca-certificates

# Копируем бинарник и миграции
COPY --from=builder /app/app .
COPY --from=builder /app/migrations ./migrations

# Открываем порт
EXPOSE 8080

# Запускаем приложение
CMD ["./app"]