# ===========================
# Build stage
# ===========================
FROM golang:1.25.1-alpine AS builder

# Set Go environment variables for static build
ENV CGO_ENABLED=0 \
    GOOS=linux \
    GOARCH=amd64

WORKDIR /app

# Copy dependency files first
COPY go.mod go.sum ./
RUN go mod download

# Copy the rest of the source code
COPY . .

# Build the Go binary
RUN go build -o server .

# ===========================
# Run stage (minimal image)
# ===========================
FROM alpine:latest

WORKDIR /app

# Install CA certificates for HTTPS
RUN apk add --no-cache ca-certificates

# Copy the binary from builder stage
COPY --from=builder /app/server .

# Copy .env file for automatic environment variables
COPY .env ./

# Expose the API port (should match .env PORT)
EXPOSE 5100

# Start the server
CMD ["sh", "-c", "./server"]
