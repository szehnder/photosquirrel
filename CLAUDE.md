# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

Photo Squirrel is a desktop application built with Go (backend) and Svelte (frontend) using the Wails framework for cross-platform desktop deployment. It finds and manages duplicate images using perceptual hashing, EXIF analysis, and AI-powered classification.

The main reason this application exists is because I have collected many images files over time, and in some cases I didn't know if I had already saved the images or photo library to my hard drive, so in an abundance of caution, I likely stored copies upon copies of things. Now finding anything I actually care about or organizing them is really hard.  I need this app to help me sift through the trolls of image files that I have, identify duplicates and help me clean them up, but above all else I need it to be careful and help ME be careful to not lose something really important like photos of my child, key moments and people, pets, etc.  The things that really matter.  It's a tool designed to efficiently let me process my image collection, organize it, and do it in a way that's really transparent and careful so I don't delete something I'll regret later.  As an example, it's probably better to separate the duplicates found into their own place, vs. truly deleting them.  I can do that later if I want to.  But getting to a clean folder of deduplicated photos with rich information about them and organized by year, searchable by labels etc is key.

## Core Development Commands

### Building and Running
```bash
# Development mode (hot reload)
wails dev

# Production build
wails build

# Frontend development (if working on UI only)
cd frontend && npm run dev
```

### Task Runner Commands
The project uses [Task](https://taskfile.dev/) for common operations via `Taskfile.yaml`:

```bash
# Database management
task db-up          # Run migrations
task db-down        # Rollback migrations
task db-reset       # Reset database

# Code generation
task gen-ts         # Generate TypeScript definitions from Go models

# Processing commands
task find-downloads /path/to/scan    # Scan directory for images
task enqueue-comparison              # Queue duplicate detection
task compare-server                  # Start comparison worker server
```

### Testing
```bash
# Run all tests
go test ./...

# Run specific package tests
go test ./pkg/finder
go test ./pkg/compare

# Frontend type checking
cd frontend && npm run check
```

## Architecture Overview

### Core Processing Pipeline
1. **Image Discovery** (`pkg/finder`) - Scans directories, extracts EXIF, generates hashes
2. **Async Processing** (`pkg/tasks`) - Redis-backed queues for classification and comparison
3. **Duplicate Detection** (`pkg/compare`) - Hamming distance comparison with confidence scoring
4. **UI Management** (`pkg/app`) - Wails bindings between Go backend and Svelte frontend

### Key Architectural Patterns

**Dependency Injection**: Uses `github.com/samber/do` throughout
- All services injected via `pkg/config/SetupDependencies()`
- Database can be PostgreSQL or MongoDB via configuration
- Services are interfaces defined in `pkg/interfaces/`

**Worker Pool Concurrency**: Configurable worker pools with channels (avoid mutexes/semaphores)
- `pkg/workerpool` provides the base worker pool implementation
- `pkg/finder` uses pools for image processing
- `pkg/tasks` handles async processing via Redis/Asynq

**Database Abstraction**: DAO pattern with dual database support
- `pkg/dao/sqlite/` - SQLite implementation (default)
- `pkg/dao/mongo/` - MongoDB implementation
- Interfaces in `pkg/interfaces/dao.go`
- Migrations in `migrations/` using goose

### Configuration System

Environment variables with `SZ_` prefix or direct names:
```bash
# Database (supports SQLite and MongoDB)
SZ_DATABASE_TYPE=sqlite  # or mongodb
SZ_SQLITE_PATH=./imagehoarder.db

# Processing
SZ_CONCURRENT_WORKERS=4
SZ_DISTANCE_THRESHOLD=10
SZ_SIZE_THRESHOLD=1024

# Classification (new multi-provider system)
CLASSIFICATION_PROVIDER=openai|anthropic|google|ollama
CLASSIFICATION_API_KEY=sk-your-api-key-here
CLASSIFICATION_MODEL=gpt-4o
```

## Key Package Functions

### `pkg/app/` - Main Application Logic
- `App` struct with Wails bindings
- Frontend API methods: `GetScanPasses()`, `StartScan()`, `ClassifyScanImages()`
- Terminal integration with PTY sessions for system monitoring
- File operations and duplicate resolution logic

### `pkg/finder/` - Image Processing
- `Run()` function orchestrates directory scanning
- Concurrent image processing with configurable worker pools
- Hash generation using `goimagehash` library
- EXIF extraction and metadata analysis

### `pkg/compare/` - Duplicate Detection
- Hamming distance calculation between image hashes
- Advanced confidence scoring with multiple factors
- Async comparison task enqueuing via Redis
- Results stored in `potential_matches` table

### `pkg/image-classifier/` - AI Classification
- **New multi-provider architecture** (replaces hardcoded Ollama)
- Supports OpenAI, Anthropic, Google, and local Ollama
- Plugin-based system with `ClassificationProvider` interface
- Async processing via Redis queues

### `pkg/models/` - Data Models
- GORM models for all database entities
- TypeScript generation via `task gen-ts`
- JSON tags for API serialization
- Support for both PostgreSQL and MongoDB

## Frontend Architecture

### Technology Stack
- **Svelte 5** with TypeScript
- **Tailwind CSS** for styling
- **TanStack Table** for data grids
- **ag-grid-enterprise** for advanced tables
- **xterm.js** for terminal integration

### Key Components
- `ImagesGrid.svelte` - Main image browser with virtual scrolling
- `ImageComparisonModal.svelte` - Side-by-side duplicate comparison
- `PotentialMatchGrid.svelte` - Duplicate match interface
- `ScanModal.svelte` - Scan configuration and progress

### Type Safety
- Generated TypeScript definitions from Go models via `task gen-ts`
- Types automatically updated when Go models change
- Wails provides type-safe Go↔TypeScript binding

## Database Schema

### Core Tables
- `image_files` - Image metadata, hashes, classifications
- `scan_passes` - Scan sessions with progress tracking
- `potential_matches` - Duplicate pairs with confidence scores
- `potential_match_details` - Detailed match info with thumbnails

### Views and Indexes
- `hash_distance_view` - Optimized duplicate detection queries
- `potential_match_details_view` - Join view for match display
- Custom indexes for performance (see `migrations/`)

## Development Guidelines

### Concurrency
- Always use configurable worker pools with channels
- Avoid mutexes and semaphores per project convention
- Example pattern in `pkg/workerpool/workerpool.go`

### Database Operations
- Use DAO pattern with interfaces for database abstraction
- Support both SQLite and MongoDB backends
- Inject database dependencies via DI container

### Error Handling
- Return errors up the call stack, don't log and return
- Use structured error types where appropriate
- Frontend displays user-friendly error messages

### Code Generation
- Run `task gen-ts` after modifying Go model structs
- Ensures frontend TypeScript types stay in sync
- Required before frontend compilation

## Testing Patterns

### Backend Testing
- Use Ginkgo/Gomega for BDD-style tests
- Test files in `pkg/models/models_suite_test.go` pattern
- Mock external dependencies (database, Redis, etc.)

### Integration Testing
- Test complete workflows (scan → classify → compare)
- Use test data in `testdata/` directory
- Test both SQLite and MongoDB backends

## Image Classification System

### Multi-Provider Support (New)
The classification system now supports multiple AI providers:

```bash
# OpenAI (recommended for accuracy)
CLASSIFICATION_PROVIDER=openai
CLASSIFICATION_API_KEY=sk-xxx

# Anthropic Claude
CLASSIFICATION_PROVIDER=anthropic
CLASSIFICATION_API_KEY=sk-ant-xxx

# Google Gemini (cost-effective)
CLASSIFICATION_PROVIDER=google
CLASSIFICATION_API_KEY=xxx

# Local Ollama (privacy-focused)
CLASSIFICATION_PROVIDER=ollama
CLASSIFICATION_BASE_URL=http://localhost:11434
CLASSIFICATION_MODEL=llava:7b
```

### Categories
Images are classified into: screenshot, logo, icon, people, nature, photo, diagram, art, document, other

### Implementation
- `pkg/image-classifier/interfaces.go` - Provider interface
- `pkg/image-classifier/providers/` - Provider implementations
- `pkg/image-classifier/manager.go` - Unified management
- `pkg/tasks/comparison-task.go` - Async processing

## Important File Locations

- `wails.json` - Wails configuration
- `Taskfile.yaml` - Development task definitions
- `migrations/` - Database schema versions
- `frontend/src/` - Svelte application
- `pkg/config/app-config.go` - Configuration management
- `CLASSIFICATION_SETUP.md` - AI provider setup guide


## Preferences
- When concurrency is called for I always prefer configurable worker pools with goroutines and channels, never mutexes or semaphores.
- I like to be reminded and/or prompted to do meaningful commits before I change gears and do some new major change.

## Development Workflow

### Plan-First Approach

For non-trivial features and significant changes, follow this structured workflow:

#### 1. Planning Phase
- Create step-by-step implementation plans in `plans/` folder
- Use numbered markdown files: `001-description.md`, `002-description.md`, etc.
- Each plan should include:
  - Objective statement
  - Detailed implementation steps
  - Code examples where helpful
  - Testing checklist
  - Files to create/modify
  - Completion criteria
- Commit the plans before beginning implementation

#### 2. Implementation Phase
- Work through plans sequentially
- Mark each plan as in-progress in your task tracker
- Implement according to the plan specifications
- Test thoroughly against the checklist
- Commit meaningful changes with descriptive messages

#### 3. Documentation Phase
- When a plan is complete, delete it from `plans/`
- Create an ADR (Architecture Decision Record) in `adr/` folder
- ADRs should capture:
  - Context and problem statement
  - Decision made
  - Consequences and trade-offs
  - Implementation notes
- Use format: `adr/YYYY-MM-DD-description.md`

#### 4. Cleanup
- Ensure all temporary plan files are removed
- ADRs preserved for historical reference
- Update relevant documentation (README, CLAUDE.md, etc.)

### When to Use This Workflow

**Use the plan-first approach for:**
- New features with multiple components
- Significant refactoring efforts
- Database schema changes
- API additions or modifications
- Complex bug fixes requiring coordination

**Skip the formal planning for:**
- Trivial bug fixes
- Documentation updates
- Single-file changes
- Code formatting or linting

### Example Workflow

```bash
# 1. Create plans
mkdir -p plans adr
# Write detailed plans...
git add plans/ && git commit -m "plan: Add implementation plans for X feature"

# 2. Implement
# Work through each plan...
git commit -m "feat: Implement database schema for X"
git commit -m "feat: Add API endpoints for X"

# 3. Document and cleanup
rm plans/001-database-schema.md
# Create ADR...
git add adr/ && git commit -m "docs: Add ADR for X feature architecture"
```

This workflow ensures:
- Clear thinking before implementation
- Traceable decision-making process
- Historical record of architectural choices
- Reduced back-and-forth during complex changes
