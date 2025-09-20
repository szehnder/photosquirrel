# Gemini Project: ImageHoarder

This document provides a comprehensive overview of the ImageHoarder project, designed to be used as a context for AI-powered development assistance.

## Project Overview

ImageHoarder is a desktop application for finding and managing duplicate images. It's built with Go for the backend and Svelte for the frontend, using the Wails framework to package them together.

The application scans directories for images, generates perceptual hashes to find similarities, and provides a user interface to review and manage potential duplicates.

### Key Technologies

*   **Backend**: Go
    *   **Framework**: Wails
    *   **Database**: PostgreSQL
    *   **ORM**: GORM
    *   **CLI**: Cobra
    *   **Web Framework**: Gin
*   **Frontend**: Svelte
    *   **Build Tool**: Vite
    *   **Styling**: Tailwind CSS
    *   **UI Components**: TanStack Table

## Building and Running

The project uses a `Taskfile.yaml` to define common tasks.

### Prerequisites

*   Go (see `go.mod` for version)
*   Node.js (see `frontend/package.json` for version)
*   PostgreSQL

### Key Commands

*   **Install Dependencies**:
    *   Backend: `go mod download`
    *   Frontend: `cd frontend && npm install`
*   **Run in Development Mode**:
    *   `wails dev`
*   **Build for Production**:
    *   `wails build`
*   **Run Tests**:
    *   `go test ./...`
*   **Database Migrations**:
    *   Run migrations: `task db-up`
    *   Rollback migrations: `task db-down`
    *   Reset database: `task db-reset`
*   **Generate TypeScript Definitions**:
    *   `task gen-ts`

## Development Conventions

*   **Backend**: The Go code is organized into packages under the `pkg` directory. The main application logic is in `pkg/app`, and the command-line interface is defined in `cmd`.
*   **Frontend**: The Svelte application is in the `frontend` directory. It uses TypeScript and follows standard Svelte project structure.
*   **API**: The Go backend exposes an API to the frontend. The `task gen-ts` command generates TypeScript definitions from the Go models, which helps keep the frontend and backend in sync.
*   **Database**: Database migrations are managed with `goose` and are located in the `migrations` directory.
*   Whenever concurrency is requested, prefer configurable worker pools with channels and avoid use of mutexes and semaphores.
