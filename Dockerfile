# Multi-stage build for WMS Operator Go Backend

# Build stage
FROM golang:1.21-alpine AS builder

# Set working directory
WORKDIR /app

# Install build dependencies
RUN apk add --no-cache git ca-certificates tzdata

# Copy go mod files
COPY go.mod go.sum ./

# Download dependencies
RUN go mod download

# Copy source code
COPY . .

# Build the application
RUN CGO_ENABLED=1 GOOS=linux go build -a -installsuffix cgo -ldflags '-extldflags "-static"' -o wms-operator ./cmd/main.go

# Final stage
FROM alpine:latest

# Install runtime dependencies
RUN apk --no-cache add ca-certificates tzdata sqlite

# Create non-root user
RUN addgroup -g 1001 -S wms && \
    adduser -u 1001 -S wms -G wms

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
    CMD wget --no-verbose --tries=1 --spider http://localhost:8080/health || exit 1

# Run the application
CMD ["./wms-operator"]
