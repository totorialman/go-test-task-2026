FROM golang:1.25.7-alpine AS builder

WORKDIR /src

# 1. НЕ КОПИРУЕМ go.work! Мы хотим, чтобы Go работал в режиме одного модуля.
# Копируем только go.mod нужного сервиса
COPY gw-exchanger/go.mod gw-exchanger/go.sum ./gw-exchanger/

# Если у вас есть replace на proto-exchange в go.mod, убедитесь, что путь верный.
# Обычно в монорепо с go.work в go.mod пишут: replace ... => ../proto-exchange
# Но так как мы копируем всё в /src, нам нужно воссоздать структуру или изменить replace.

# ЛУЧШИЙ ПОДХОД ДЛЯ ЭТОГО ВАРИАНТА:
# Скопировать ВСЕ исходники, но НЕ копировать go.work.
# Тогда go.mod будет искать соседей относительно себя, а так как мы скопируем всё COPY . ., это сработает.

# Шаг 1: Копируем весь код проекта (чтобы пути ../proto-excharge существовали физически)
COPY . .

# Шаг 2: Заходим в папку сервиса и скачиваем зависимости. 
# Так как go.work нет, Go будет смотреть только в go.mod этого сервиса.
# Флаг -mod=mod разрешит обновить go.sum если чего-то нет, но лучше просто download.
WORKDIR /src/gw-exchanger
RUN go mod download

# Шаг 3: Сборка
# Возвращаемся в корень или остаемся в папке, главное указать путь к main
RUN CGO_ENABLED=0 GOOS=linux go build -mod=readonly -o /app/exchanger ./cmd/main.go

# --- Runner ---
FROM alpine
COPY --from=builder /app/exchanger /app/exchanger

WORKDIR /app
COPY --from=builder /usr/local/go/lib/time/zoneinfo.zip /
ENV TZ="Europe/Moscow"
ENV ZONEINFO=/zoneinfo.zip
EXPOSE 50051
ENTRYPOINT ["/app/exchanger"]