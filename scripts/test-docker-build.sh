#!/bin/bash

# Script to test Docker-based Wails build locally
# This mimics what happens in CI and can be used for debugging

set -e

echo "Building Wails Docker image..."
docker build -t wails-builder -f .github/docker/wails-builder.Dockerfile .github/docker/

echo "Testing build environment..."
docker run --rm wails-builder /bin/bash -c "
    echo 'Go version:' && go version
    echo 'Node version:' && node --version
    echo 'Wails version:' && wails version
    echo 'PKG-Config check:'
    pkg-config --exists gtk+-3.0 && echo '✓ GTK3 found' || echo '✗ GTK3 missing'
    pkg-config --exists webkit2gtk-4.1 && echo '✓ WebKit2GTK-4.1 found' || echo '- WebKit2GTK-4.1 not found'
    pkg-config --exists webkit2gtk-4.0 && echo '✓ WebKit2GTK-4.0 found' || echo '- WebKit2GTK-4.0 not found'
"

echo "Building application..."
docker run --rm \
    -v "$(pwd)":/workspace \
    -w /workspace \
    -e GOOS=linux \
    -e GOARCH=amd64 \
    -e CGO_ENABLED=1 \
    wails-builder \
    /bin/bash -c "
        echo 'Installing frontend dependencies...'
        cd frontend && npm ci && cd ..
        echo 'Building Wails application...'
        wails build -platform linux/amd64 -ldflags '-s -w'
    "

echo "Build completed! Check build/bin/ for artifacts."
ls -la build/bin/ || echo "No build artifacts found"

echo "Fixing file ownership for local use..."
./scripts/fix-ownership.sh