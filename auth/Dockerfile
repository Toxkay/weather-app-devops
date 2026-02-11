# syntax=docker/dockerfile:1

# ============================================
# Build Stage: Compile the Go application
# ============================================
FROM golang:1.22-alpine AS builder

WORKDIR /app

# Install git for Go module dependencies that might require it
RUN apk add --no-cache git

# Copy Go module files first for better Docker layer caching
COPY src/main/go.mod src/main/go.sum ./

# Copy local authdb module (required if go.mod has a replace directive)
COPY src/authdb ./authdb

# Download dependencies
RUN go mod download

# Copy application source code
COPY src/main/ ./

# Build a statically-linked binary for Alpine Linux
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -ldflags="-w -s" -o /out/auth-service

# ============================================
# Runtime Stage: Minimal Alpine image
# ============================================
FROM alpine:3.20

WORKDIR /app

# Create non-root user for security
RUN adduser -D -H -s /sbin/nologin appuser

# Copy compiled binary from builder stage
COPY --from=builder /out/auth-service ./app

# Switch to non-root user
USER appuser

# Expose the port the auth service listens on
EXPOSE 8080

# Run the application
CMD ["./app"]
