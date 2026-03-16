FROM golang:1.25.7-alpine AS builder

WORKDIR /src

COPY gw-exchanger/go.mod gw-exchanger/go.sum ./gw-exchanger/
COPY . .

WORKDIR /src/gw-exchanger
RUN go mod download

RUN CGO_ENABLED=0 GOOS=linux go build -mod=readonly -o /app/exchanger ./cmd/main.go

FROM alpine
COPY --from=builder /app/exchanger /app/exchanger

WORKDIR /app
COPY --from=builder /usr/local/go/lib/time/zoneinfo.zip /
ENV TZ="Europe/Moscow"
ENV ZONEINFO=/zoneinfo.zip
EXPOSE 50051
ENTRYPOINT ["/app/exchanger"]