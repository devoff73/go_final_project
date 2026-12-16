# Этап сборки: компилируем статический бинарник для Linux.
FROM golang:1.24 AS builder

WORKDIR /src

# Сначала зависимости — этот слой кэшируется, пока не меняются go.mod/go.sum.
COPY go.mod go.sum ./
RUN go mod download

COPY main.go ./
COPY pkg ./pkg

# Драйвер modernc.org/sqlite написан на чистом Go, поэтому CGO не нужен.
RUN CGO_ENABLED=0 GOOS=linux go build -o /todo .

# Финальный образ: только бинарник и файлы фронтенда.
FROM ubuntu:latest

WORKDIR /app

COPY --from=builder /todo ./todo
COPY web ./web

# Каталог для файла БД — на него монтируется каталог с хоста.
RUN mkdir -p /data

ENV TODO_PORT=7540 \
    TODO_DBFILE=/data/scheduler.db
# TODO_PASSWORD не задаётся в образе — передавайте его при запуске: -e TODO_PASSWORD=...

EXPOSE 7540

CMD ["./todo"]
