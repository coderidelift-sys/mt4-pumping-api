# Multi-stage build for MT4 Pumping API
# Stage 1: Build stage
FROM golang:1.24.2-alpine AS builder

# Install build dependencies
RUN apk add --no-cache \
    git \
    ca-certificates \
    tzdata

# Set working directory
WORKDIR /app

# Copy go mod files
COPY go.mod go.sum ./

# Download dependencies
RUN go mod download

# Copy source code
COPY . .

# Build the application
RUN CGO_ENABLED=1 GOOS=linux GOARCH=amd64 go build \
    -ldflags="-w -s" \
    -o mt4-pumping-api \
    ./main.go

# Stage 2: Runtime stage
FROM alpine:3.19

# Install runtime dependencies
RUN apk add --no-cache \
    wine \
    ca-certificates \
    libc6-compat \
    bash \
    curl \
    && rm -rf /var/cache/apk/*

# Set Wine to non-GUI mode
ENV DISPLAY=:0
ENV WINEDEBUG=-all

# Create non-root user and group
RUN addgroup -S winegroup && adduser -S wineuser -G winegroup

# Create application directory
WORKDIR /app

# Copy application files from builder stage
COPY --from=builder /app/mt4-pumping-api ./
COPY --from=builder /app/.env ./
COPY --from=builder /app/mtmanapi.dll ./

# Create necessary directories
RUN mkdir -p /app/logs /app/tmp && \
    chown -R wineuser:winegroup /app

# Switch to non-root user
USER wineuser

# Health check
HEALTHCHECK --interval=30s --timeout=10s --start-period=5s --retries=3 \
    CMD curl -f http://localhost:8080/health || exit 1

# Expose port (if needed for health checks)
EXPOSE 8080

# Set environment variables
ENV APP_ENV=production
ENV LOG_LEVEL=info
ENV LOG_FORMAT=json
ENV LOG_OUTPUT=both

# Run the application
CMD ["wine", "mt4-pumping-api"]
