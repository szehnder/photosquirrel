#!/bin/bash

echo "=== ImageHoarder Classification Debug Script ==="
echo

# Check if Docker Compose services are running
echo "1. Checking Docker Compose services..."
docker-compose ps

echo
echo "2. Checking Redis connection..."
docker-compose exec redis redis-cli --raw ping

echo
echo "3. Checking Ollama connection..."
curl -s http://localhost:11434/api/tags || echo "Ollama not accessible on localhost:11434"

echo
echo "4. Checking classification queue..."
docker-compose exec redis redis-cli --raw LLEN asynq:classification:default

echo
echo "5. Checking classification server logs..."
docker-compose logs --tail=20 classify-server

echo
echo "6. Testing Ollama from within Docker network..."
docker-compose exec classify-server curl -s http://ollama:11434/api/tags || echo "Ollama not accessible from classify-server"

echo
echo "7. Checking if classification tasks are being enqueued..."
docker-compose exec redis redis-cli --raw LRANGE asynq:classification:default 0 -1 | head -5

echo
echo "=== Debug Complete ==="
echo
echo "To manually test classification:"
echo "1. Start classification server: docker-compose up classify-server"
echo "2. Enqueue test tasks: go run cmd/main.go classify-async"
echo "3. Monitor logs: docker-compose logs -f classify-server" 