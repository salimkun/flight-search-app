FROM golang:1.23.0 AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

# Build static binary
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o main-service .

FROM alpine:latest

WORKDIR /root/

COPY --from=builder /app/main-service .

CMD ["./main-service"]

