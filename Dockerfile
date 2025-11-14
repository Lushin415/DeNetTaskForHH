FROM golang:1.25-alpine AS builder

WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o main ./main.go

# Используем тот же образ для запуска (не нужно ca-certificates)
FROM golang:1.25-alpine

WORKDIR /root/
COPY --from=builder /app/main .
COPY --from=builder /app/internal ./internal
COPY --from=builder /app/pkg ./pkg
COPY --from=builder /app/db ./db

EXPOSE 8080
CMD ["./main"]