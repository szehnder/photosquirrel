# Multi-stage Dockerfile for Photo Squirrel (ImageHoarder)
# Supports multi-architecture builds (amd64, arm64)

# Build stage for frontend
FROM --platform=$BUILDPLATFORM node:24-alpine AS frontend-builder
WORKDIR /app/frontend

# Copy package files and install dependencies
COPY frontend/package*.json ./
RUN npm ci --only=production

# Copy frontend source and build
COPY frontend/ .
RUN npm run build

# Build stage for Go backend
FROM --platform=$BUILDPLATFORM golang:1.21-alpine AS backend-builder

# Install build dependencies
RUN apk add --no-cache \
    gcc \
    musl-dev \
    pkgconfig \
    gtk+3.0-dev \
    webkit2gtk-dev

# Set build arguments for cross-compilation
ARG TARGETPLATFORM
ARG BUILDPLATFORM
ARG TARGETOS
ARG TARGETARCH

# Set Go environment for cross-compilation
ENV CGO_ENABLED=1
ENV GOOS=$TARGETOS
ENV GOARCH=$TARGETARCH

# Install cross-compilation tools if needed
RUN if [ "$TARGETARCH" = "arm64" ] && [ "$BUILDPLATFORM" != "$TARGETPLATFORM" ]; then \
    apk add --no-cache gcc-aarch64-linux-musl; \
    export CC=aarch64-linux-musl-gcc; \
    fi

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
FROM alpine:3.18

# Install runtime dependencies
RUN apk add --no-cache \
    ca-certificates \
    gtk+3.0 \
    webkit2gtk \
    && rm -rf /var/cache/apk/*

# Create non-root user
RUN addgroup -g 1001 -S appgroup && \
    adduser -u 1001 -S appuser -G appgroup

# Create directories
RUN mkdir -p /app/data /app/logs && \
    chown -R appuser:appgroup /app

# Copy built application
COPY --from=backend-builder --chown=appuser:appgroup /app/build/bin/* /app/

# Set working directory and user
WORKDIR /app
USER appuser

# Expose default ports (if the app serves HTTP)
EXPOSE 8080

# Health check
HEALTHCHECK --interval=30s --timeout=3s --start-period=5s --retries=3 \
    CMD ["./imagehoarder", "--health-check"] || exit 1

# Set entrypoint
ENTRYPOINT ["./imagehoarder"]

# Default command
CMD ["--help"]

# Labels for metadata
LABEL org.opencontainers.image.title="Photo Squirrel (ImageHoarder)"
LABEL org.opencontainers.image.description="Desktop application for finding and managing duplicate images"
LABEL org.opencontainers.image.source="https://github.com/your-username/imagehoarder"
LABEL org.opencontainers.image.licenses="MIT"
LABEL org.opencontainers.image.documentation="https://github.com/your-username/imagehoarder/blob/main/README.md"