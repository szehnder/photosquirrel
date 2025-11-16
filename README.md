# Photo Squirrel 🐿️

A desktop application for finding and managing duplicate images using advanced perceptual hashing, AI-powered classification, and intelligent duplicate detection.

![Build Status](https://github.com/szehnder/photosquirrel/workflows/CI%2FCD%20Pipeline/badge.svg)
[![Coverage](https://codecov.io/gh/szehnder/photosquirrel/branch/main/graph/badge.svg)](https://codecov.io/gh/szehnder/photosquirrel)
[![Go Report Card](https://goreportcard.com/badge/github.com/szehnder/photosquirrel)](https://goreportcard.com/report/github.com/szehnder/photosquirrel)
[![Quality Gate Status](https://sonarcloud.io/api/project_badges/measure?project=photosquirrel&metric=alert_status)](https://sonarcloud.io/summary/new_code?id=photosquirrel)
[![Security Rating](https://sonarcloud.io/api/project_badges/measure?project=photosquirrel&metric=security_rating)](https://sonarcloud.io/summary/new_code?id=photosquirrel)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](https://opensource.org/licenses/MIT)

## 🌟 Features

### Core Capabilities
- **Intelligent Duplicate Detection**: Advanced perceptual hashing with multiple algorithms (Average, Difference, Perception, Wavelet)
- **AI-Powered Classification**: Multi-provider support (OpenAI, Anthropic, Google, Ollama) for automatic image categorization
- **High Performance**: Concurrent processing with configurable worker pools for large image collections
- **Cross-Platform**: Native desktop application for Windows, macOS, and Linux using Wails framework
- **Modern UI**: Responsive Svelte frontend with dark/light themes and accessibility features

### Advanced Features
- **Content-Based Image Retrieval (CBIR)**: Deep learning features for semantic image search
- **Machine Learning Pipeline**: Scene classification, object detection, and quality assessment
- **Plugin Architecture**: Extensible system for custom processing and classification providers
- **Real-time Analytics**: Comprehensive dashboard with insights and recommendations
- **Command Palette**: Universal ⌘K interface for quick actions and navigation

## 🚀 Quick Start

### Prerequisites
- Go 1.21 or higher
- Node.js 20 or higher
- Wails CLI (`go install github.com/wailsapp/wails/v2/cmd/wails@latest`)
- PostgreSQL or MongoDB database
- Redis server

### Development Setup

1. **Clone the repository**
   ```bash
   git clone https://github.com/szehnder/photosquirrel.git
   cd photosquirrel
   ```

2. **Install dependencies**
   ```bash
   # Go dependencies
   go mod download

   # Frontend dependencies
   cd frontend && npm install && cd ..
   ```

3. **Configure environment**
   ```bash
   # Copy example configuration
   cp .env.example .env

   # Edit configuration for your setup
   vim .env
   ```

4. **Set up database**
   ```bash
   # Install Task runner (if not already installed)
   go install github.com/go-task/task/v3/cmd/task@latest

   # Run database migrations
   task db-up
   ```

5. **Start development server**
   ```bash
   wails dev
   ```

## 🏗️ Architecture

Photo Squirrel is built with a modern, layered architecture designed for performance and extensibility:

```mermaid
graph TB
    subgraph "Frontend Layer"
        UI[Svelte UI Components]
        CP[Command Palette]
        VG[Virtual Grid]
        TH[Theme System]
    end

    subgraph "Application Layer"
        API[Wails API Bindings]
        APP[Application Controller]
        WS[WebSocket Handler]
    end

    subgraph "Business Logic Layer"
        FIND[Image Finder]
        CLS[Classification Engine]
        CMP[Comparison Engine]
        ML[ML Pipeline]
        CBIR[CBIR System]
    end

    subgraph "Infrastructure Layer"
        POOL[Worker Pools]
        CACHE[Multi-layer Cache]
        QUEUE[Redis Queues]
        PLUGIN[Plugin System]
    end

    subgraph "Data Layer"
        DAO[Data Access Objects]
        PG[(PostgreSQL)]
        MONGO[(MongoDB)]
        REDIS[(Redis Cache)]
    end

    subgraph "External Services"
        OPENAI[OpenAI API]
        ANTHROPIC[Anthropic API]
        GOOGLE[Google API]
        OLLAMA[Local Ollama]
    end

    UI --> API
    CP --> API
    VG --> API
    TH --> API

    API --> APP
    APP --> WS

    APP --> FIND
    APP --> CLS
    APP --> CMP
    APP --> ML
    APP --> CBIR

    FIND --> POOL
    CLS --> CACHE
    CMP --> QUEUE
    ML --> PLUGIN

    POOL --> DAO
    CACHE --> REDIS
    QUEUE --> REDIS
    PLUGIN --> DAO

    DAO --> PG
    DAO --> MONGO

    CLS --> OPENAI
    CLS --> ANTHROPIC
    CLS --> GOOGLE
    CLS --> OLLAMA
```

### Key Design Patterns

- **Plugin Architecture**: Extensible providers for classification, hashing, and processing
- **Event-Driven Architecture**: Loose coupling with event sourcing and async processing
- **Worker Pool Concurrency**: Configurable parallelism without mutex contention
- **Multi-Database Support**: PostgreSQL and MongoDB via DAO pattern
- **Dependency Injection**: Clean architecture with `github.com/samber/do`

## Technology Stack

### Backend
- **Go**: Core application logic and image processing
- **Wails**: Desktop application framework
- **PostgreSQL/MongoDB**: Database for image metadata and scan results
- **Redis**: Async task queues and caching
- **GORM**: Object-relational mapping
- **goimagehash**: Perceptual hashing library
- **Asynq**: Redis-based task processing

### Frontend
- **Svelte 5**: Modern reactive UI framework with TypeScript
- **Tailwind CSS**: Utility-first styling with theme system
- **TanStack Table**: Advanced data grids
- **ag-grid-enterprise**: Enterprise table features
- **xterm.js**: Terminal integration

## 🔧 Configuration

### Environment Variables

```bash
# Database Configuration (PostgreSQL)
SZ_PSQL_HOST=localhost
SZ_PSQL_PORT=5432
SZ_PSQL_USER=username
SZ_PSQL_PASSWORD=password
SZ_PSQL_DATABASE=imagehoarder

# Alternative: MongoDB
SZ_MONGO_URI=mongodb://localhost:27017/imagehoarder

# Redis Configuration
SZ_REDIS_HOST=localhost
SZ_REDIS_PORT=6379
SZ_REDIS_PASSWORD=

# Processing Configuration
SZ_CONCURRENT_WORKERS=4
SZ_DISTANCE_THRESHOLD=10
SZ_SIZE_THRESHOLD=1024
SZ_BATCH_SIZE=100

# Classification Provider (see CLASSIFICATION_SETUP.md)
CLASSIFICATION_PROVIDER=openai
CLASSIFICATION_API_KEY=sk-...
CLASSIFICATION_MODEL=gpt-4o
```

### AI Classification Providers

Photo Squirrel supports multiple AI providers for image classification. See [CLASSIFICATION_SETUP.md](CLASSIFICATION_SETUP.md) for detailed configuration instructions.

| Provider | Accuracy | Cost | Privacy | Setup Complexity |
|----------|----------|------|---------|------------------|
| OpenAI   | ⭐⭐⭐⭐⭐ | 💰💰💰 | ☁️ | Easy |
| Anthropic| ⭐⭐⭐⭐⭐ | 💰💰💰 | ☁️ | Easy |
| Google   | ⭐⭐⭐⭐ | 💰💰 | ☁️ | Easy |
| Ollama   | ⭐⭐⭐ | Free | 🏠 | Medium |

**Recommendation**: Start with Google Gemini for cost-effectiveness, upgrade to OpenAI GPT-4o for maximum accuracy.

## 🧪 Testing

### Running Tests

```bash
# All tests
go test ./...

# Specific package tests
go test ./pkg/finder
go test ./pkg/compare

# With coverage
go test -race -coverprofile=coverage.out ./...
go tool cover -html=coverage.out

# Frontend tests
cd frontend && npm test
```

### Test Categories

- **Unit Tests**: Individual component testing with mocks
- **Integration Tests**: End-to-end workflow testing
- **Performance Tests**: Load testing with large image sets
- **Database Tests**: Both PostgreSQL and MongoDB backends

## 📦 Building and Deployment

### Local Builds

```bash
# Development build
wails build

# Production build with optimizations
wails build -ldflags "-s -w"

# Cross-platform builds
wails build -platform windows/amd64
wails build -platform darwin/arm64
wails build -platform linux/amd64
```

### Docker Deployment

```bash
# Build multi-architecture image
docker buildx build --platform linux/amd64,linux/arm64 -t photo-squirrel .

# Run with Docker Compose
docker-compose up -d
```

### CI/CD Pipeline

The project includes a comprehensive GitHub Actions workflow that:

- 🔒 **Security Scanning**: Trivy vulnerability scanning and CodeQL analysis
- 🧪 **Testing**: Unit tests, integration tests, and coverage reporting
- 🏗️ **Multi-Platform Builds**: Windows, macOS, and Linux binaries
- 🐳 **Docker**: Multi-architecture container builds
- 📊 **Coverage**: Automated coverage reporting to Codecov
- 🚀 **Releases**: Automated GitHub releases with artifacts

```mermaid
sequenceDiagram
    participant Dev as Developer
    participant GH as GitHub
    participant GA as GitHub Actions
    participant SEC as Security Scan
    participant TEST as Test Suite
    participant BUILD as Build Matrix
    participant DOCKER as Docker Build
    participant REL as Release

    Dev->>GH: Push code / Create PR
    GH->>GA: Trigger workflow

    par Security & Testing
        GA->>SEC: Run Trivy + CodeQL
        GA->>TEST: Run unit/integration tests
    end

    TEST->>GA: Coverage report

    par Multi-platform Builds
        GA->>BUILD: Linux AMD64/ARM64
        GA->>BUILD: Windows AMD64
        GA->>BUILD: macOS AMD64/ARM64
        GA->>DOCKER: Multi-arch containers
    end

    BUILD->>GA: Build artifacts
    DOCKER->>GA: Container images

    alt Tag push
        GA->>REL: Create GitHub release
        REL->>GH: Publish artifacts
    end
```

## 📚 Documentation

- **[Architecture Guide](docs/ARCHITECTURE.md)**: Detailed system design and patterns
- **[Classification Setup](CLASSIFICATION_SETUP.md)**: AI provider configuration
- **[Plugin Development](docs/PLUGINS.md)**: Creating custom plugins
- **[Contributing](CONTRIBUTING.md)**: Development guidelines and standards
- **[Code of Conduct](CODE_OF_CONDUCT.md)**: Community guidelines
- **[Security Policy](SECURITY.md)**: Security reporting and best practices
- **[Changelog](CHANGELOG.md)**: Version history and release notes

## 🤝 Contributing

We welcome contributions! Please see our [Contributing Guide](CONTRIBUTING.md) for details on:

- Code standards and conventions
- Testing requirements
- Pull request process
- Development environment setup

### Development Commands

```bash
# Task runner commands (see Taskfile.yaml)
task db-up              # Run migrations
task db-down            # Rollback migrations
task db-reset           # Reset database
task gen-ts             # Generate TypeScript definitions
task find-downloads     # Scan directory for images
task enqueue-comparison # Queue duplicate detection
task compare-server     # Start comparison worker

# Development workflows
wails dev               # Hot reload development
wails build             # Production build
go test ./...           # Run tests
```

## 📄 License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

## 🙏 Acknowledgments

- **Wails Framework**: Cross-platform desktop application framework
- **Svelte**: Reactive UI framework
- **GORM**: Go ORM for database operations
- **Asynq**: Redis-based task queue
- **goimagehash**: Perceptual hashing algorithms

---

**Photo Squirrel** - Because managing your image collection shouldn't be nuts! 🐿️🌰


## For Claude Code

When making architectural changes:
1. Read `docs/adr/adr-instructions.md`
2. Create an ADR following the template
3. Update both README.md and ADR-INDEX.md in the adr directory