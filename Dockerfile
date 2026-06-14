# Этап 1: Сборка бинарника
FROM golang:1.25.5-alpine AS builder
WORKDIR /build

# Копируем файлы зависимостей
COPY go.mod go.sum ./
RUN go mod download

# Копируем исходный код приложения
COPY . .

# Собираем оптимизированный бинарник для Linux
RUN CGO_ENABLED=0 GOOS=linux go build -o /build/auth_app ./cmd/app/main.go

# Этап 2: Финальный легковесный контейнер для запуска
FROM alpine:3.19
WORKDIR /app

# Копируем скомпилированный файл из предыдущего этапа
COPY --from=builder /build/auth_app .
# Указываем точку входа
ENTRYPOINT ["./auth_app"]