# Multi-stage build for NanoDB

# Build stage
FROM golang:1.21-alpine AS builder

# Install build dependencies
RUN apk add --no-cache git make

# Set working directory
WORKDIR /app

# Copy go mod files
COPY go.mod go.sum ./

# Download dependencies
RUN go mod download

# Copy source code
COPY . .

# Build the application
RUN make build

# Runtime stage
FROM alpine:latest

# Install runtime dependencies
RUN apk --no-cache add ca-certificates tzdata

# Create non-root user
RUN addgroup -g 1001 -S nanodb && \
    adduser -u 1001 -S nanodb -G nanodb

# Set working directory
WORKDIR /app

# Copy binary from builder stage
COPY --from=builder /app/bin/nanodb /app/nanodb

# Copy scripts and config
COPY --from=builder /app/scripts /app/scripts
COPY --from=builder /app/config /app/config

# Create data and log directories
RUN mkdir -p /app/data /app/logs && \
    chown -R nanodb:nanodb /app

# Switch to non-root user
USER nanodb

# Expose port
EXPOSE 3306

# Health check
HEALTHCHECK --interval=30s --timeout=3s --start-period=5s --retries=3 \
    CMD nc -z localhost 3306 || exit 1

# Run the application
CMD ["./nanodb"]
