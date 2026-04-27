FROM golang:1.23.0-alpine AS builder

RUN apk update && apk add --no-cache git openssh tzdata build-base python3 net-tools

WORKDIR /app

COPY .env.example .env
COPY . .

RUN go mod tidy && \
    go build -o transaction-service

FROM alpine:3.20

RUN apk update && apk upgrade --no-cache && \
    apk add --no-cache tzdata curl && \
    mkdir -p /app/logs

WORKDIR /app

EXPOSE 8088

COPY --from=builder /app/transaction-service /app/
COPY certs /app/certs/

ENTRYPOINT ["/app/transaction-service"]