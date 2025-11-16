# Photo Squirrel Documentation

Welcome to the Photo Squirrel documentation! This directory contains comprehensive guides, architectural decision records, and technical documentation.

## 📖 Quick Navigation

### For Users

- **[Main README](../README.md)** - Project overview, features, and quick start
- **[Classification Setup](../CLASSIFICATION_SETUP.md)** - Configure AI providers for image classification
- **[Security Policy](../SECURITY.md)** - Security best practices and vulnerability reporting
- **[Changelog](../CHANGELOG.md)** - Version history and release notes

### For Contributors

- **[Contributing Guide](../CONTRIBUTING.md)** - How to contribute to the project
- **[Code of Conduct](../CODE_OF_CONDUCT.md)** - Community guidelines
- **[Architecture Guide](ARCHITECTURE.md)** - System design and patterns
- **[Plugin Development](PLUGINS.md)** - Creating custom plugins and extensions

### For Developers

- **[Architecture Decision Records (ADRs)](adr/README.md)** - Historical context for architectural decisions
- **[ADR Instructions](adr/adr-instructions.md)** - How to create and maintain ADRs
- **[Development Guide](../CLAUDE.md)** - Detailed development instructions and conventions

## 📂 Documentation Structure

```
docs/
├── README.md                          # This file - documentation index
├── ARCHITECTURE.md                    # System architecture and design patterns
├── PLUGINS.md                         # Plugin development guide
├── adr/                               # Architecture Decision Records
│   ├── README.md                      # ADR index
│   ├── adr-instructions.md           # How to write ADRs
│   ├── template.md                   # ADR template
│   ├── ADR-001-establish-adr-process.md
│   ├── ADR-002-flagged-images-database-schema.md
│   ├── ADR-003-flagged-images-backend-api.md
│   ├── ADR-004-export-folder-settings.md
│   ├── ADR-005-export-service-implementation.md
│   ├── ADR-006-flagged-images-frontend-ui.md
│   ├── 2025-10-11-cluster-based-duplicate-management.md
│   └── 2025-10-11-export-tracking-for-flagged-images.md
└── archive/                           # Archived documentation
    ├── CLASSIFICATION.md              # Legacy Ollama-only classification guide
    ├── GEMINI.md                      # Legacy AI context file
    ├── DOCKER_SETUP.md               # Docker setup (now in README)
    ├── CLUSTER_IMPLEMENTATION.md     # Implementation notes (superseded by ADRs)
    ├── TESTING_SUMMARY.md            # Testing notes
    ├── TESTDATA_RESET.md             # Test data management
    ├── WEBSOCKET_FIX.md              # WebSocket troubleshooting
    └── WEBSOCKET_TROUBLESHOOTING.md  # WebSocket debugging

```

## 🎯 Getting Started

### For New Users

1. Read the [Main README](../README.md) for project overview and quick start
2. Follow the [Classification Setup Guide](../CLASSIFICATION_SETUP.md) to configure AI providers
3. Review the [Security Policy](../SECURITY.md) for best practices

### For New Contributors

1. Read the [Contributing Guide](../CONTRIBUTING.md) for development setup
2. Review the [Code of Conduct](../CODE_OF_CONDUCT.md)
3. Explore the [Architecture Guide](ARCHITECTURE.md) to understand the system
4. Browse [ADRs](adr/README.md) to understand past decisions

### For Core Developers

1. Familiarize yourself with [CLAUDE.md](../CLAUDE.md) for development conventions
2. Study the [ADR process](adr/adr-instructions.md) for documenting decisions
3. Review recent [ADRs](adr/README.md) for context on major features
4. Understand the [Plugin Architecture](PLUGINS.md) for extensibility

## 🔍 Key Concepts

### Architecture Patterns

- **Plugin Architecture**: Extensible providers for classification, hashing, and processing
- **Worker Pool Concurrency**: Configurable parallelism without mutex contention
- **Multi-Database Support**: PostgreSQL and MongoDB via DAO pattern
- **Dependency Injection**: Clean architecture with `github.com/samber/do`
- **Event-Driven Processing**: Async tasks with Redis queues

### Core Components

- **Image Finder** (`pkg/finder`) - Directory scanning and hash generation
- **Classification Engine** (`pkg/image-classifier`) - Multi-provider AI classification
- **Comparison Engine** (`pkg/compare`) - Duplicate detection with confidence scoring
- **Queue System** (`pkg/queue`, `pkg/tasks`) - Redis-backed async processing
- **Application Layer** (`pkg/app`) - Wails bindings and API

## 📝 Documentation Standards

### When to Write Documentation

- **User-Facing Changes**: Update relevant guides in root directory
- **API Changes**: Update inline code documentation and generate TypeScript types
- **Architectural Decisions**: Create an ADR following the [ADR process](adr/adr-instructions.md)
- **New Features**: Update CHANGELOG.md and relevant guides
- **Breaking Changes**: Document in CHANGELOG.md with migration guide

### Documentation Best Practices

1. **Keep it Current**: Update docs when code changes
2. **Be Clear**: Use simple language and examples
3. **Be Concise**: Focus on essential information
4. **Use Diagrams**: Mermaid diagrams for complex flows
5. **Link Liberally**: Connect related documentation
6. **Version Control**: Commit docs with related code changes

## 🔗 External Resources

- **[Wails Documentation](https://wails.io/docs/introduction)** - Desktop framework
- **[Svelte 5 Documentation](https://svelte-5-preview.vercel.app/docs/introduction)** - Frontend framework
- **[GORM Documentation](https://gorm.io/docs/)** - Go ORM
- **[Asynq Documentation](https://github.com/hibiken/asynq)** - Task queue
- **[Task Documentation](https://taskfile.dev/)** - Task runner

## 🙋 Getting Help

- **Questions**: [GitHub Discussions](https://github.com/szehnder/photosquirrel/discussions)
- **Bugs**: [GitHub Issues](https://github.com/szehnder/photosquirrel/issues)
- **Security**: See [Security Policy](../SECURITY.md)

---

**Last Updated**: Auto-generated on repository preparation for public release

**Maintainers**: See [CONTRIBUTING.md](../CONTRIBUTING.md) for contact information
