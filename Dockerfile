# Build stage
FROM golang:1.21-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN go build -o personal-financial-agent .

# Run stage
FROM alpine:3.19

WORKDIR /app

COPY --from=builder /app/personal-financial-agent .

EXPOSE 8080

CMD ["./personal-financial-agent"]
