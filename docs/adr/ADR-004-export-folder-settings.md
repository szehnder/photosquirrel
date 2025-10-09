# ADR-004: Export Folder Settings

**Date:** 2025-10-09
**Status:** Accepted

## Problem
Users need to export flagged images to a safe location to preserve important photos during duplicate cleanup. The export destination should be configurable with a sensible default, and users should be able to change it through the settings UI. The system needs to remember the user's preferred export location across sessions.

## Decision
Add a `default_flagged_export_path` field to the `app_settings` table with these characteristics:
- Default value: `./flagged_exports` (relative to application directory)
- Stored as TEXT in database
- Persisted with other application settings
- Exposed through two API endpoints:
  - `GetDefaultExportPath() (string, error)` - Retrieve current setting
  - `SetDefaultExportPath(path string) error` - Update setting

Database migration v8 adds this field with ALTER TABLE statement.

## Rationale
- **Store in app_settings:** Keeps all user preferences in one place, consistent with existing patterns
- **Default to relative path:** `./flagged_exports` ensures it works out-of-the-box without configuration
- **Simple field addition:** ALTER TABLE is sufficient; no complex schema changes needed
- **Dedicated API methods:** Separate from GetSettings/SaveSettings for efficiency and clarity
- **TEXT type:** Supports paths of any reasonable length on all platforms
- **No validation in database:** Path validation happens at export time (more flexible)

## Consequences
- **Benefits:**
  - Users can configure export location once and reuse it
  - Sensible default works immediately without setup
  - Persists across application restarts
  - Easy to expose in settings UI
  - Separate API methods avoid loading all settings just to get export path
  - Compatible with both absolute and relative paths
  - Cross-platform (TEXT field supports any path format)

- **Tradeoffs:**
  - No path validation at settings save time (could save invalid path)
  - Relative paths are relative to application working directory (could be confusing)
  - No path history or "recent exports" tracking
  - Single default path (can't save multiple presets)
  - Settings UI needs directory picker implementation

## Alternatives
- **Hard-coded export path:** No flexibility; users can't change it
- **Environment variable only:** Not user-friendly; requires technical knowledge
- **Store in separate config file:** Adds complexity; settings already in database
- **Multiple preset paths:** More complex UI and database schema for marginal benefit
- **Path validation on save:** Too restrictive; paths might not exist yet, or might be network paths
- **Store absolute paths only:** Less portable; breaks if user moves application directory

## Implementation Notes
- Migration: `pkg/database/migrations.go` version 8
- Model field: `pkg/models/app-settings.go` - `DefaultFlaggedExportPath string`
- API methods in `pkg/app/app.go`:
  ```go
  func (a *App) GetDefaultExportPath() (string, error)
  func (a *App) SetDefaultExportPath(path string) error
  ```
- Default value in migration: `./flagged_exports`
- Uses existing SettingsService for database operations
- TypeScript bindings auto-generated for frontend
- Frontend can use `OpenDirectoryDialog()` to browse for folders
- Path creation happens at export time, not when setting is saved
- Future enhancement: Add path validation and directory picker in settings UI
