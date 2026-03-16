FROM golang:1.25.7-alpine AS builder

WORKDIR /src

COPY gw-notification/go.mod gw-notification/go.sum ./gw-notification/
COPY . .

WORKDIR /src/gw-notification
RUN go mod download

RUN CGO_ENABLED=0 GOOS=linux go build -mod=readonly -o /app/notification ./cmd/main.go

FROM alpine
COPY --from=builder /app/notification /app/notification

WORKDIR /app
COPY --from=builder /usr/local/go/lib/time/zoneinfo.zip /
ENV TZ="Europe/Moscow"
ENV ZONEINFO=/zoneinfo.zip
ENTRYPOINT ["/app/notification"]