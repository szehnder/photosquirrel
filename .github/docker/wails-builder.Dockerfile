# Wails Builder Docker Image
# Based on Ubuntu with all dependencies for building Wails applications
FROM ubuntu:22.04

# Prevent interactive prompts during package installation
ENV DEBIAN_FRONTEND=noninteractive

# Install system dependencies
RUN apt-get update && apt-get install -y \
    # Build essentials
    build-essential \
    pkg-config \
    curl \
    git \
    # GTK and WebKit dependencies
    libgtk-3-dev \
    libwebkit2gtk-4.1-dev \
    libglib2.0-dev \
    libgdk-pixbuf2.0-dev \
    libcairo2-dev \
    libpango1.0-dev \
    libatk1.0-dev \
    libharfbuzz-dev \
    libsoup-3.0-dev \
    # Additional utilities
    xvfb \
    && rm -rf /var/lib/apt/lists/*

# Install Go
ENV GO_VERSION=1.24.7
RUN curl -fsSL https://golang.org/dl/go${GO_VERSION}.linux-amd64.tar.gz | tar -xzC /usr/local
ENV PATH="/usr/local/go/bin:${PATH}"

# Install Node.js
ENV NODE_VERSION=20
RUN curl -fsSL https://deb.nodesource.com/setup_${NODE_VERSION}.x | bash - \
    && apt-get install -y nodejs

# Install Wails CLI
RUN go install github.com/wailsapp/wails/v2/cmd/wails@latest
ENV PATH="/root/go/bin:${PATH}"

# Create compatibility symlink for webkit2gtk-4.0 (Wails expects this)
RUN WEBKIT_PC=$(find /usr/lib /usr/share -name "webkit2gtk-4.1.pc" 2>/dev/null | head -1) && \
    if [ -n "$WEBKIT_PC" ]; then \
        WEBKIT_DIR=$(dirname "$WEBKIT_PC") && \
        ln -sf "$WEBKIT_PC" "$WEBKIT_DIR/webkit2gtk-4.0.pc" && \
        echo "Created webkit2gtk-4.0.pc symlink"; \
    fi

# Verify installations
RUN go version && \
    node --version && \
    npm --version && \
    wails version && \
    pkg-config --exists gtk+-3.0 && \
    (pkg-config --exists webkit2gtk-4.1 || pkg-config --exists webkit2gtk-4.0) && \
    echo "All dependencies verified successfully"

# Set working directory
WORKDIR /workspace

# Set display for GUI applications (if needed)
ENV DISPLAY=:99

# Default command
CMD ["/bin/bash"]