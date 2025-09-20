#!/bin/bash

# Start Photo Squirrel without GPU support
# This script is for machines without NVIDIA GPU

echo "🐿️  Starting Photo Squirrel (CPU-only mode)"
echo "----------------------------------------"

# Check if docker-compose.override.yml exists and disable it
if [ -f "docker-compose.override.yml" ]; then
    echo "📋 Disabling GPU services..."
    mv docker-compose.override.yml docker-compose.override.yml.disabled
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

# Classification (External AI Providers)
# Uncomment and configure one of the following:

# OpenAI
#CLASSIFICATION_PROVIDER=openai
#CLASSIFICATION_API_KEY=sk-your-openai-key
#CLASSIFICATION_MODEL=gpt-4o

# Anthropic
#CLASSIFICATION_PROVIDER=anthropic
#CLASSIFICATION_API_KEY=sk-ant-your-key
#CLASSIFICATION_MODEL=claude-3-sonnet-20240229

# Google
#CLASSIFICATION_PROVIDER=google
#CLASSIFICATION_API_KEY=your-google-api-key
#CLASSIFICATION_MODEL=gemini-pro
EOF
    echo "📝 Please edit .env file with your configuration"
fi

echo "🚀 Starting services: db, redis, worker..."
echo "💡 To add classification, configure .env and add 'classify-server' to the command"
echo ""

# Start the services
docker-compose up db redis worker

echo ""
echo "✨ Services started! You can now run the main application with:"
echo "   wails dev"
echo ""
echo "🔧 Monitor services at:"
echo "   - Asynq Monitor: http://localhost:8080"
echo "   - Database: localhost:5432"
echo "   - Redis: localhost:6379"