FROM golang:1.25-alpine AS builder

# Рабочая директория внутри контейнера
WORKDIR /app

# Копирование go.mod и go.sum и скачивание зависимостей
COPY go.mod go.sum ./
RUN go mod download

# Копирование всего проекта
COPY . .

#Бинарник
RUN go build -o server ./cmd/server.go

#Финальный образ
FROM alpine:latest
WORKDIR /root/

#Копирование бинарного файла
COPY --from=builder /app/server .

#Экспортирование порта
EXPOSE 8080

# Команда запуска
CMD ["./server"]
