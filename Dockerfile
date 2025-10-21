# Multi-stage Dockerfile for Photo Squirrel (ImageHoarder)
# For cross-platform builds, use: docker buildx build --platform linux/amd64,linux/arm64

# Build stage for frontend
FROM node:25-alpine AS frontend-builder
WORKDIR /app/frontend

# Copy package files and install dependencies
COPY frontend/package*.json ./
RUN npm ci --only=production

# Copy frontend source and build
COPY frontend/ .
RUN npm run build

# Build stage for Go backend
FROM golang:1.25-alpine AS backend-builder

# Install build dependencies
RUN apk add --no-cache \
    gcc \
    musl-dev \
    pkgconfig \
    gtk+3.0-dev \
    webkit2gtk-dev

# Set Go environment
ENV CGO_ENABLED=1

WORKDIR /app

# Copy Go modules and download dependencies
COPY go.mod go.sum ./
RUN go mod download

# Copy backend source
COPY . .

# Copy frontend build output
COPY --from=frontend-builder /app/frontend/dist ./frontend/dist

# Install Wails CLI
RUN go install github.com/wailsapp/wails/v2/cmd/wails@latest

# Build the application
RUN wails build -clean -ldflags "-s -w -X main.version=$(git describe --tags --always --dirty)"

# Production stage
FROM alpine:3.22

# Install runtime dependencies
RUN apk add --no-cache \
    ca-certificates \
    gtk+3.0 \
    webkit2gtk \
    && rm -rf /var/cache/apk/*

# Create non-root user
RUN addgroup -g 1001 -S appgroup && \
    adduser -u 1001 -S appuser -G appgroup

# Create directories for embedded databases
RUN mkdir -p /app/data /app/logs && \
    chown -R appuser:appgroup /app

# Copy built application
COPY --from=backend-builder --chown=appuser:appgroup /app/build/bin/* /app/

# Set working directory and user
WORKDIR /app
USER appuser

# Set environment variables for embedded databases
ENV DATABASE_TYPE=sqlite
ENV SQLITE_DATABASE_PATH=/app/data/imagehoarder.db
ENV QUEUE_STORE_PATH=/app/data/queues.db

# Expose default ports (if the app serves HTTP)
EXPOSE 8080

# Health check (basic process check since it's a desktop app)
HEALTHCHECK --interval=30s --timeout=3s --start-period=5s --retries=3 \
    CMD pgrep photosquirrel || exit 1

# Set entrypoint
ENTRYPOINT ["./photosquirrel"]

# Default command
CMD ["--help"]

# Labels for metadata
LABEL org.opencontainers.image.title="Photo Squirrel (ImageHoarder)"
LABEL org.opencontainers.image.description="Desktop application for finding and managing duplicate images"
LABEL org.opencontainers.image.source="https://github.com/your-username/imagehoarder"
LABEL org.opencontainers.image.licenses="MIT"
LABEL org.opencontainers.image.documentation="https://github.com/your-username/imagehoarder/blob/main/README.md"