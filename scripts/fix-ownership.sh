#!/bin/bash

# Fix ownership of files created by Docker container
# Run this after Docker builds to ensure local user can access files

echo "Fixing ownership of Docker-generated files..."

# Use the same Docker image to fix ownership
docker run --rm \
    -v "$(pwd)":/workspace \
    -w /workspace \
    wails-builder \
    /bin/bash -c "
        chown -R $(id -u):$(id -g) frontend/wailsjs/ 2>/dev/null || true
        chown -R $(id -u):$(id -g) frontend/node_modules/ 2>/dev/null || true
        chown -R $(id -u):$(id -g) frontend/.svelte-kit/ 2>/dev/null || true
        chown -R $(id -u):$(id -g) frontend/dist/ 2>/dev/null || true
        chown -R $(id -u):$(id -g) build/ 2>/dev/null || true
        find . -user root -exec chown $(id -u):$(id -g) {} + 2>/dev/null || true
        echo 'Ownership fixed!'
    "

echo "Done! You can now run 'wails dev' without permission issues."