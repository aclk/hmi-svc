# Multi-stage build for WMS Operator Go Backend

# Build stage - using Debian for better CGO compatibility
FROM golang:1.24-bookworm AS builder

# Set working directory
WORKDIR /app

# Install build dependencies
RUN apt-get update && apt-get install -y --no-install-recommends \
    gcc \
    libc6-dev \
    libsqlite3-dev \
    ca-certificates \
    tzdata \
    && rm -rf /var/lib/apt/lists/*

# Copy go mod files
COPY go.mod go.sum ./

# Download dependencies
RUN go mod download

# Copy source code
COPY . .

# Install Wire for dependency injection
RUN go install github.com/google/wire/cmd/wire@latest

# Generate Wire code
RUN wire gen ./cmd/server

# Build the application with proper build path
RUN CGO_ENABLED=1 GOOS=linux go build \
    -ldflags '-s -w' \
    -o wms-operator \
    ./cmd/server

# Final stage - using Debian slim for CGO compatibility
FROM debian:bookworm-slim

# Install runtime dependencies
RUN apt-get update && apt-get install -y --no-install-recommends \
    ca-certificates \
    tzdata \
    libsqlite3-0 \
    curl \
    && rm -rf /var/lib/apt/lists/*

# Create non-root user
RUN groupadd -g 1001 wms && \
    useradd -u 1001 -g wms -m wms

# Set working directory
WORKDIR /app

# Copy binary from builder stage
COPY --from=builder /app/wms-operator .

# Copy configuration files
COPY --from=builder /app/config.example.yaml ./config.yaml
COPY --from=builder /app/docs ./docs

# Create necessary directories
RUN mkdir -p /app/data /app/logs /app/uploads /app/backups

# Change ownership to wms user
RUN chown -R wms:wms /app

# Switch to non-root user
USER wms

# Expose port
EXPOSE 8080

# Health check
HEALTHCHECK --interval=30s --timeout=3s --start-period=5s --retries=3 \
    CMD curl -f http://localhost:8080/health || exit 1

# Run the application
CMD ["./wms-operator"]
