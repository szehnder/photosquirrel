# Image Classification Setup Guide

Photo Squirrel now supports multiple AI providers for image classification, allowing you to choose between local and cloud-based solutions.

## Quick Setup

### Option 1: OpenAI GPT-4 Vision (Recommended)

1. Get an OpenAI API key from https://platform.openai.com/api-keys
2. Set environment variables:
```bash
export CLASSIFICATION_PROVIDER=openai
export CLASSIFICATION_API_KEY=sk-your-api-key-here
export CLASSIFICATION_MODEL=gpt-4o
```

### Option 2: Anthropic Claude

1. Get an Anthropic API key from https://console.anthropic.com/
2. Set environment variables:
```bash
export CLASSIFICATION_PROVIDER=anthropic
export CLASSIFICATION_API_KEY=sk-ant-your-anthropic-key-here
export CLASSIFICATION_MODEL=claude-3-sonnet-20240229
```

### Option 3: Google Gemini

1. Get a Google API key from https://makersuite.google.com/app/apikey
2. Set environment variables:
```bash
export CLASSIFICATION_PROVIDER=google
export CLASSIFICATION_API_KEY=AIzaSy-your-google-api-key-here
export CLASSIFICATION_MODEL=gemini-pro-vision
```

### Option 4: Local Ollama (No API key needed)

1. Install Ollama: https://ollama.com/
2. Pull a vision model:
```bash
ollama pull llava:7b
# or for better quality (requires more RAM):
ollama pull llava:13b
```
3. Set environment variables:
```bash
export CLASSIFICATION_PROVIDER=ollama
export CLASSIFICATION_MODEL=llava:7b
# Optional: if Ollama is on a different machine:
# export CLASSIFICATION_BASE_URL=http://your-server:11434
```

## Configuration Options

### Environment Variables

| Variable | Description | Default |
|----------|-------------|---------|
| `CLASSIFICATION_PROVIDER` | Provider to use (`ollama`, `openai`, `anthropic`, `google`) | `ollama` |
| `CLASSIFICATION_API_KEY` | API key for cloud providers | - |
| `CLASSIFICATION_BASE_URL` | Custom endpoint URL | Provider-specific |
| `CLASSIFICATION_MODEL` | Model to use | Provider-specific |
| `CLASSIFICATION_TIMEOUT` | Request timeout in seconds | 30 |
| `CLASSIFICATION_MAX_RETRIES` | Number of retry attempts | 3 |

### Using .env File

Create a `.env` file in your project root:

```env
# Copy from .env.classification.example
CLASSIFICATION_PROVIDER=openai
CLASSIFICATION_API_KEY=sk-your-api-key-here
CLASSIFICATION_MODEL=gpt-4o
CLASSIFICATION_TIMEOUT=30
CLASSIFICATION_MAX_RETRIES=3
```

## Provider Comparison

| Provider | Speed | Accuracy | Cost | Setup Complexity |
|----------|-------|----------|------|------------------|
| **OpenAI GPT-4o** | Fast | Excellent | Medium | Easy |
| **Anthropic Claude** | Fast | Excellent | Medium | Easy |
| **Google Gemini** | Fast | Very Good | Low | Easy |
| **Ollama (Local)** | Slow | Good | Free | Medium |

## Supported Image Categories

The system classifies images into these categories:

- **screenshot**: Computer/mobile interfaces, app windows, UI elements
- **logo**: Company logos, brand symbols, corporate branding
- **icon**: Simple symbols, app icons, interface icons
- **people**: Human faces, portraits, group photos, selfies
- **nature**: Landscapes, animals, plants, outdoor scenes
- **photo**: General photographs, snapshots, event photos
- **diagram**: Charts, graphs, technical drawings, flowcharts
- **art**: Paintings, drawings, artistic works, illustrations
- **document**: Text documents, papers, forms, certificates
- **other**: Anything that doesn't fit above categories

## Usage

### From the UI

1. Start a new scan in the Photo Squirrel interface
2. Check the "Enable Classification" option
3. Classification will run automatically after scanning completes

### From Command Line

```bash
# Set your provider configuration first
export CLASSIFICATION_PROVIDER=openai
export CLASSIFICATION_API_KEY=sk-your-api-key-here

# Run classification on a scan pass
./imagehoarder classify-scan --scan-pass-id 123
```

### Programmatically

```go
// Create classification manager
manager, err := image_classifier.NewClassificationManagerSimple()
if err != nil {
    log.Fatal(err)
}
defer manager.Close()

// Classify single image
result, err := manager.ClassifyImage("/path/to/image.jpg")
if err != nil {
    log.Fatal(err)
}
fmt.Printf("Classification: %s\n", result)

// Classify all images in a scan pass
err = manager.ClassifyScanImages(scanPassID)
if err != nil {
    log.Fatal(err)
}
```

## Performance Considerations

### Cloud Providers
- **Concurrent requests**: Most providers allow multiple concurrent requests
- **Rate limits**: OpenAI: 500 RPM, Anthropic: 1000 RPM, Google: varies
- **Cost optimization**: Use batching and caching to minimize API calls

### Local Ollama
- **Memory requirements**:
  - llava:7b requires ~8GB RAM
  - llava:13b requires ~16GB RAM
- **GPU acceleration**: Ollama can use GPU if available (CUDA/ROCm)
- **Processing time**: 2-10 seconds per image depending on hardware

## Troubleshooting

### Common Issues

1. **"API key is required" error**
   - Ensure your API key environment variable is set correctly
   - Check that the key hasn't expired

2. **"Provider not found" error**
   - Verify `CLASSIFICATION_PROVIDER` is set to a valid value
   - Check spelling: `ollama`, `openai`, `anthropic`, or `google`

3. **Ollama connection failed**
   - Ensure Ollama is running: `ollama serve`
   - Check the URL: `curl http://localhost:11434/api/tags`
   - Verify the model is pulled: `ollama list`

4. **Slow classification with Ollama**
   - Use GPU acceleration if available
   - Consider using a smaller model (llava:7b vs llava:13b)
   - Increase `CLASSIFICATION_TIMEOUT` for slow hardware

### Testing Your Setup

```bash
# Test provider connectivity
curl -X POST http://localhost:8080/api/health/classification

# Test classification
curl -X POST http://localhost:8080/api/classify \
  -H "Content-Type: application/json" \
  -d '{"image_path": "/path/to/test/image.jpg"}'
```

## Migration from Old Ollama-only Setup

If you were using the old hardcoded Ollama setup:

1. **No code changes needed** - the new system is backward compatible
2. **Environment variables**: Old `OLLAMA_URL` and `OLLAMA_MODEL` still work
3. **New flexibility**: You can now switch providers without code changes

### Migration Steps

1. **Keep existing setup working**:
```bash
# Old way (still works)
export OLLAMA_URL=http://localhost:11434
export OLLAMA_MODEL=llava:7b

# New way (preferred)
export CLASSIFICATION_PROVIDER=ollama
export CLASSIFICATION_BASE_URL=http://localhost:11434
export CLASSIFICATION_MODEL=llava:7b
```

2. **Test new provider** (optional):
```bash
# Switch to OpenAI for testing
export CLASSIFICATION_PROVIDER=openai
export CLASSIFICATION_API_KEY=sk-your-api-key-here
# Restart application
```

3. **Update production configuration**:
   - Add provider configuration to your deployment scripts
   - Update environment variable management
   - Consider using secrets management for API keys

## Cost Optimization Tips

### For Cloud Providers

1. **Use caching**: Results are automatically cached in the database
2. **Batch processing**: Process images in batches during off-peak hours
3. **Smart filtering**: Skip images that are obviously not worth classifying
4. **Model selection**: Use appropriate models (cheaper ones for simple images)

### Cost Estimates (as of 2024)

- **OpenAI GPT-4o**: ~$0.01-0.03 per image
- **Anthropic Claude**: ~$0.01-0.02 per image
- **Google Gemini**: ~$0.005-0.01 per image
- **Ollama (Local)**: Free (only electricity/hardware costs)

## Security Considerations

### API Keys
- Store API keys in environment variables, not in code
- Use secrets management in production (AWS Secrets Manager, etc.)
- Rotate API keys regularly
- Monitor API usage for unexpected spikes

### Data Privacy
- **Cloud providers**: Images are sent to external services
- **Local Ollama**: Images stay on your machine
- **Compliance**: Check if your use case requires local processing (GDPR, HIPAA, etc.)

### Network Security
- Use HTTPS for all API communications (automatically handled)
- Consider VPN or private networks for sensitive data
- Monitor network traffic for debugging

## Advanced Configuration

### Custom Prompts

You can modify the classification prompt in the provider files:
- `pkg/image-classifier/providers/openai.go`
- `pkg/image-classifier/providers/anthropic.go`
- etc.

### Adding New Providers

1. Implement the `ClassificationProvider` interface
2. Add the provider to `CreateProvider()` function
3. Update documentation and examples

### Performance Monitoring

```go
// Add metrics collection
manager.GetProviderInfo() // Returns provider stats
manager.Health()          // Check provider health
```

## Need Help?

1. Check the logs for detailed error messages
2. Test with a single image first before batch processing
3. Verify your provider's API status page
4. Consider starting with Ollama for testing (no API costs)
5. Open an issue with your configuration and error details