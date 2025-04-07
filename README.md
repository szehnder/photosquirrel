# Image Hoarder Service

A service for finding, processing, and managing image files. It extracts image details, EXIF data, and stores them in a database for easy access and comparison.

## Features

- Scans directories for image files
- Extracts image hashes and EXIF data
- Stores image metadata in TimescaleDB
- Provides a comparison server for finding similar images
- Uses Redis for task queue management
- Includes a web interface for monitoring tasks (Asynqmon)

## Prerequisites

- Docker and Docker Compose
- Go 1.16 or later
- Required environment variables (see below)

## Environment Variables

The following environment variables are required:

```bash
# Database Configuration
SZ_PSQL_USER=your_db_user
SZ_PSQL_PASSWORD=your_db_password
SZ_PSQL_DATABASE=your_db_name

# Redis Configuration
SZ_REDIS_PASSWORD=your_redis_password
```

## Quick Start

1. Set up your environment variables
2. Start the services:
   ```bash
   docker-compose up -d
   ```
3. Run database migrations:
   ```bash
   task db-up
   ```
4. Start the worker service:
   ```bash
   docker-compose up worker
   ```

## Available Commands

The application provides several commands through the Taskfile:

- `task find-downloads`: Scans the Downloads folder for images
- `task enqueue-comparison`: Enqueues image comparison tasks
- `task compare-server`: Starts the comparison server
- `task gen-ts`: Generates TypeScript definitions for models
- `task db-up`: Runs database migrations forward
- `task db-down`: Rolls back database migrations
- `task db-reset`: Resets the database to initial state

## Architecture

```mermaid
graph TD;
  FindImages[Find Image Files] --> ExtractImageTask;
  subgraph ImageDetailsWorkerPool 
      subgraph ExtractImageTask[Extract Details Task]
          ReadImageAsHash[Read Image as Hash];
          ReadImageAsHash --> ExtractExifData[Extract Exif Data];
          ExtractExifData --> SaveToDB[Save to DB];    
          end
  end
```

## Services

- **TimescaleDB**: Stores image metadata and EXIF data
- **Redis**: Manages task queues
- **Asynqmon**: Web interface for monitoring tasks (available at http://localhost:8080)
- **Worker**: Processes image files and extracts metadata

## Development

To run the application locally:

1. Start the required services:
   ```bash
   docker-compose up -d db redis asyncmon
   ```

2. Run database migrations:
   ```bash
   task db-up
   ```

3. Start the worker:
   ```bash
   docker-compose up worker
   ```

4. Run the find command to scan for images:
   ```bash
   task find-downloads
   ```

## License

[Add your license information here]