#!/bin/bash

# Start Photo Squirrel with GPU support
# This script is for machines with NVIDIA GPU

echo "🐿️  Starting Photo Squirrel (GPU mode with Ollama)"
echo "-----------------------------------------------"

# Check for GPU support
if ! command -v nvidia-smi &> /dev/null; then
    echo "❌ nvidia-smi not found. Make sure NVIDIA drivers are installed."
    echo "💡 Use start-cpu.sh instead for CPU-only mode."
    exit 1
fi

# Check if docker-compose.override.yml exists
if [ ! -f "docker-compose.override.yml" ]; then
    if [ -f "docker-compose.override.yml.disabled" ]; then
        echo "📋 Enabling GPU services..."
        mv docker-compose.override.yml.disabled docker-compose.override.yml
    else
        echo "❌ docker-compose.override.yml not found. GPU configuration missing."
        exit 1
    fi
fi

# Check for .env file
if [ ! -f ".env" ]; then
    echo "⚠️  Warning: .env file not found. Creating a template..."
    cat > .env << EOF
# Database
PSQL_USER=postgres
PSQL_PASSWORD=changeme-secure-password
PSQL_DATABASE=imagehoarder

# Redis
REDIS_PASSWORD=changeme-redis-password

# Local Ollama Classification
CLASSIFICATION_PROVIDER=ollama
OLLAMA_URL=http://ollama:11434
OLLAMA_MODEL=llava:7b
EOF
    echo "📝 .env file created with Ollama configuration"
fi

echo "🚀 Starting services: db, redis, worker, ollama..."
echo "⏳ First startup may take a while to download the Ollama model..."
echo ""

# Start the services
docker-compose up db redis worker ollama

echo ""
echo "✨ Services started! You can now run the main application with:"
echo "   wails dev"
echo ""
echo "🔧 Monitor services at:"
echo "   - Asynq Monitor: http://localhost:8080"
echo "   - Database: localhost:5432"
echo "   - Redis: localhost:6379"
echo "   - Ollama API: http://localhost:11434"
echo ""
echo "📦 To download the Ollama model manually:"
echo "   docker-compose exec ollama ollama pull llava:7b"