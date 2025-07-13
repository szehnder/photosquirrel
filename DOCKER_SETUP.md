# Docker Setup for ImageHoarder

## Overview

When running ImageHoarder in Docker containers, the services need access to the host filesystem to read image files. This document explains how the Docker setup works and how file access is handled.

## File Access in Docker

### Problem
When running in Docker containers, the services cannot directly access files on the host filesystem. The image classification and processing tasks need to read image files that are stored on the host system.

### Solution
The Docker Compose configuration mounts the entire host filesystem at `/host` inside the containers:

```yaml
volumes:
  # Mount the host filesystem to allow access to image files
  - /:/host:ro
```

### Path Adjustment
The application automatically detects when it's running in a Docker container and adjusts file paths accordingly:

1. **Detection**: The code checks for the presence of `/host` directory
2. **Path Adjustment**: If `/host` exists, absolute paths are prefixed with `/host`
3. **Transparency**: The adjustment is transparent to the rest of the application

### Code Changes
The following functions have been updated to handle Docker path adjustment:

- `pkg/image-classifier/classifier.go` - `ClassifyImage()`
- `pkg/image-handler/image-handler.go` - `LoadImage()`
- `pkg/core/thumbnailer.go` - `LoadImageThumbnail()`
- `pkg/finder/finder.go` - `extractEXIFData()`

### Example
- **Host path**: `/home/user/photos/image.jpg`
- **Container path**: `/host/home/user/photos/image.jpg`

## Services with File Access

The following Docker services have host filesystem access:

- `classify-server`: For image classification tasks
- `worker`: For general image processing tasks

## Security Considerations

- The host filesystem is mounted as read-only (`:ro`)
- Only the necessary services have file access
- The application only reads files, never writes to the host filesystem

## Troubleshooting

### File Access Issues
If classification jobs are failing with "file not found" errors:

1. **Check volume mount**: Ensure the volume is properly mounted
   ```bash
   docker-compose exec classify-server ls /host
   ```

2. **Verify file paths**: Check that the file paths in the database are correct
   ```sql
   SELECT file_path FROM image_files LIMIT 5;
   ```

3. **Test file access**: Try to read a file from within the container
   ```bash
   docker-compose exec classify-server cat /host/path/to/test/image.jpg
   ```

### Permission Issues
If you encounter permission issues:

1. **Check file permissions**: Ensure the host files are readable
2. **Docker user**: The container runs as root by default, so permissions should not be an issue

## Development

When developing locally, the path adjustment is automatically disabled when `/host` is not present, so the code works both in Docker and local development environments. 