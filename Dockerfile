# Build stage
FROM golang:1.21-alpine AS builder

# Install git and ca-certificates (needed for fetching dependencies)
RUN apk add --no-cache git ca-certificates tzdata

# Set working directory
WORKDIR /app

# Copy go mod files
COPY go.mod go.sum ./

# Download dependencies
RUN go mod download

# Copy source code
COPY . .

# Build the application
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o downloadbot .

# Final stage
FROM python:3.11-alpine

# Install system dependencies and yt-dlp
RUN apk add --no-cache \
    ca-certificates \
    tzdata \
    ffmpeg \
    && pip install --no-cache-dir yt-dlp

# Create non-root user
RUN addgroup -g 1001 -S appgroup && \
    adduser -u 1001 -S appuser -G appgroup

# Set working directory
WORKDIR /app

# Copy binary from builder
COPY --from=builder /app/downloadbot .

# Create temp directory and cookies directory with proper permissions
RUN mkdir -p /app/temp /app/cookies && \
    chown -R appuser:appgroup /app

# Switch to non-root user
USER appuser

# Command to run
CMD ["./downloadbot"]
