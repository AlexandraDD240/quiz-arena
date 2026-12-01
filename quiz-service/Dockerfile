FROM golang:alpine AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o app ./cmd/app/main.go

FROM alpine:latest
WORKDIR /app
COPY --from=builder /app/app .
COPY --from=builder /app/config.docker.yaml .
COPY --from=builder /app/internal/pb/swagger ./internal/pb/swagger
EXPOSE 8081 50051
CMD ["./app"]