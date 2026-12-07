FROM golang:1.26-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o main ./cmd/main.go

FROM alpine:3.22

WORKDIR /app
RUN apk add --no-cache ca-certificates tzdata && adduser -D -H -u 10001 app \
    && mkdir -p /app/uploads && chown app:app /app/uploads
COPY --from=builder /app/main .

USER app
EXPOSE 8082

HEALTHCHECK --interval=10s --timeout=3s --start-period=5s --retries=3 \
  CMD wget -qO- http://127.0.0.1:8082/ping > /dev/null || exit 1

CMD ["./main"]
