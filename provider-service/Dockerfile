FROM golang:1.19-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN go build -o provider-service main.go

FROM alpine:latest

WORKDIR /root/

COPY --from=builder /app/provider-service .

CMD ["./provider-service"]