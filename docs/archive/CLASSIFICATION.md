# Image Classification with Ollama

Photo Squirrel now supports AI-powered image classification using Ollama. This feature can categorize images into predefined categories like logos, icons, people, nature, photos, diagrams, screenshots, and more.

**Note**: Classification is always processed asynchronously using Redis queues for better performance and scalability.

## Prerequisites

1. **Install Ollama**: Download and install Ollama from [ollama.ai](https://ollama.ai)

2. **Pull the LLaVA model**: Run the following command to download the recommended model:
   ```bash
   ollama pull llava:7b
   ```

3. **Start Ollama**: Make sure Ollama is running:
   ```bash
   ollama serve
   ```

4. **Redis**: Required for async task processing
   ```bash
   # Install Redis (Ubuntu/Debian)
   sudo apt install redis-server
   
   # Or use Docker
   docker run -d -p 6379:6379 redis:alpine
   ```

5. **Docker (optional)**: If using Docker Compose, ensure Docker is installed and running

## Configuration

The classification feature uses the following environment variables (all optional):

- `OLLAMA_URL`: Ollama server URL (default: `http://localhost:11434`)
- `OLLAMA_MODEL`: Model to use for classification (default: `llava:7b`)

## Classification Categories

The classifier recognizes the following categories:

- **screenshot**: Computer screenshots, software interfaces, desktop captures, application windows, browser screenshots, mobile screenshots, UI elements, menus, toolbars, dialog boxes, error messages, system notifications
- **logo**: Company logos, brand symbols, text-based graphics, corporate branding, product logos
- **icon**: Simple graphical symbols, interface icons, small graphics, app icons, system icons, button icons
- **people**: Human faces, portraits, groups of people, selfies, family photos, group shots
- **nature**: Landscapes, animals, plants, outdoor scenes, wildlife, scenery, natural environments
- **photo**: General photographs, snapshots, candid shots, event photos, travel photos
- **diagram**: Charts, graphs, technical drawings, schematics, flowcharts, blueprints, architectural plans
- **art**: Paintings, drawings, artistic works, illustrations, digital art, creative designs
- **document**: Text documents, papers, forms, letters, certificates, printed materials
- **other**: Anything that doesn't fit the above categories

## Enhanced Screenshot Detection

The classifier has been specifically optimized for screenshot detection:

- **Filename hints**: The classifier uses the filename as additional context to improve accuracy
- **Enhanced prompts**: Detailed instructions for identifying various types of screenshots
- **Fallback logic**: If the AI classification is unclear, filename keywords are used as a backup
- **Screenshot keywords**: Files with names containing "screenshot", "screen", "capture", "shot", "desktop", "window", "app", "ui", or "interface" are automatically flagged as screenshots

## Usage

### Desktop Application

1. **Start a new scan** with classification enabled:
   - Click "New Scan"
   - Select your folder
   - Check "Enable image classification (requires Ollama with llava model)"
   - Click "Start Scan"

2. **Classify existing images**:
   - Select a scan pass
   - Click "Classify All Images" to classify all images in the scan
   - Or select individual images using checkboxes and click "Classify Selected"

3. **View classifications**:
   - After classification, results are displayed in the "Classification" column
   - Click on any image row to see detailed information including classification
   - Classifications are stored in the database and persist across sessions

### Command Line

#### Enqueue Classification Tasks
```bash
# Enqueue classification tasks for scan pass ID 1
go run cmd/main.go classify-async 1

# Enqueue classification tasks for the most recent scan pass
go run cmd/main.go classify-async
```

#### Start Classification Worker
```bash
# Start the dedicated classification worker
go run cmd/main.go classify-server
```

## Docker Compose

If using Docker Compose, the classification server will automatically start with the required dependencies:

```bash
# Start all services including classification
docker-compose up -d

# Pull the required model
docker-compose exec ollama ollama pull llava:7b

# View classification server logs
docker-compose logs -f classify-server
```

## Performance Tips

- **Batch processing**: Use "Classify All" for large scans to process images efficiently
- **Selective classification**: Use checkboxes to classify only specific images
- **Filename conventions**: Use descriptive filenames with keywords like "screenshot" or "desktop" for better accuracy
- **Model caching**: The LLaVA model is cached locally, so subsequent classifications are faster
- **Async processing**: All classification is processed asynchronously for better performance

## Troubleshooting

1. **Ollama not running**: Ensure Ollama is started with `ollama serve`
2. **Model not found**: Pull the model with `ollama pull llava:7b`
3. **Redis not running**: Start Redis server or use Docker: `docker run -d -p 6379:6379 redis:alpine`
4. **Classification worker not running**: Start the classification server with `go run cmd/main.go classify-server`
5. **Classification errors**: Check the application logs for detailed error messages
6. **Poor accuracy**: Try renaming files to include descriptive keywords
7. **Slow performance**: The first classification may be slower as the model loads 