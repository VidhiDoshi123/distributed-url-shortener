# Stage 1: Build the Go binary
FROM golang:1.26-alpine AS builder

WORKDIR /app

# Install system certificates and building dependencies
RUN apk add --no-cache git ca-certificates

# Copy dependency mappings
COPY go.mod go.sum ./

# Cache dependencies
RUN go mod download

# Copy project source files
COPY . .

# Compile optimized static binary
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-w -s" -o /app/server ./cmd/server

# Stage 2: Final minimal execution container
FROM alpine:3.19

WORKDIR /app

# Copy ssl certificates
COPY --from=builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/

# Copy main binary from build step
COPY --from=builder /app/server .

# REST API port
EXPOSE 8080

# gRPC API port
EXPOSE 9090

# Start server
CMD ["./server"]
