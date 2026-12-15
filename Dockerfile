# Этап 1: Сборка бинарника
FROM golang:alpine AS builder

WORKDIR /app

COPY go.mod go.sum* ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /app/crawler .

# Этап 2: Минимальный образ для запуска
FROM alpine:latest

RUN apk add --no-cache ca-certificates

WORKDIR /app

COPY --from=builder /app/crawler ./crawler
COPY --from=builder /app/groups.txt ./groups.txt
COPY --from=builder /app/certs/ ./certs/

EXPOSE 8080

ENTRYPOINT ["./crawler"]
CMD ["-port", ":8080"]