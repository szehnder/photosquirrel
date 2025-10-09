# ADR-003: Flagged Images Backend API

**Date:** 2025-10-09
**Status:** Accepted

## Problem
The frontend needs a comprehensive API to manage flagged images, including flagging/unflagging images, updating notes and tags, retrieving flagged images for display, and checking flag status. The API must integrate seamlessly with the Wails framework and provide type-safe bindings to the Svelte frontend.

## Decision
Implement 7 backend API methods exposed through Wails bindings in `pkg/app/app.go`:

1. `FlagImage(imageFileID uint, notes string, tags []string) (*models.FlaggedImage, error)` - Create a new flag
2. `UnflagImage(imageFileID uint) error` - Remove a flag
3. `UpdateFlaggedImageNotes(imageFileID uint, notes string) error` - Update notes only
4. `UpdateFlaggedImageTags(imageFileID uint, tags []string) error` - Update tags only
5. `GetFlaggedImages() ([]models.FlaggedImage, error)` - Get all flagged images with preloaded ImageFile data
6. `GetFlaggedImagesCount() (int, error)` - Get count for UI badges
7. `IsFlagged(imageFileID uint) (bool, error)` - Check flag status for individual images

All methods use the injected `FlaggedImageDAO` service and follow the existing error handling patterns.

## Rationale
- **Complete CRUD coverage:** Methods support all necessary operations without frontend needing to make multiple calls
- **Separate update methods:** UpdateNotes and UpdateTags allow granular updates without requiring clients to re-send all data
- **Preloaded relationships:** GetFlaggedImages preloads ImageFile data to avoid N+1 queries from frontend
- **Count endpoint:** Dedicated count method is more efficient than getting all images just to count them
- **IsFlagged check:** Allows UI to show flag status without fetching all flags
- **Wails integration:** Methods automatically get TypeScript bindings and type safety
- **Dependency injection:** Uses injected DAO service for testability and separation of concerns

## Consequences
- **Benefits:**
  - Type-safe API between Go and TypeScript via Wails
  - Clean separation: API layer in app.go, business logic in DAO
  - Efficient data fetching with proper preloading
  - Easy to test and mock DAO layer
  - Automatically generates frontend bindings
  - Consistent error handling across all methods
  - Supports batch operations (GetFlaggedImages returns all)

- **Tradeoffs:**
  - GetFlaggedImages loads all flags at once (could be slow with thousands of flagged images)
  - No pagination support (acceptable for initial version)
  - Tags passed as []string array, requiring frontend to manage structure
  - No bulk flag/unflag operations
  - Each API call requires DAO call (no caching layer)

## Alternatives
- **Single UpdateFlaggedImage method:** Would require passing all fields even for partial updates; less efficient
- **Pagination on GetFlaggedImages:** More complex, not needed initially; can add later if performance issues arise
- **GraphQL-style flexible queries:** Overkill for this use case; Wails RPC is simpler and type-safe
- **WebSocket streaming for real-time updates:** Not necessary; flagging is user-driven, not real-time collaborative
- **Caching layer:** Adds complexity; database queries are fast enough with proper indexes

## Implementation Notes
- File: `pkg/app/app.go` - all 7 methods added
- Uses injected `flaggedImageDAO` from DI container
- Auto-generates TypeScript bindings in `frontend/wailsjs/go/app/App.d.ts` and `App.js`
- Frontend types include:
  ```typescript
  FlagImage(imageFileID: number, notes: string, tags: string[]): Promise<models.FlaggedImage>
  GetFlaggedImages(): Promise<models.FlaggedImage[]>
  IsFlagged(imageFileID: number): Promise<boolean>
  ```
- GetFlaggedImages uses `Preload("ImageFile")` to avoid N+1 queries
- Error handling: errors bubble up from DAO layer, Wails handles serialization
- GetFlaggedImagesCount returns `len(flaggedImages)` - simple and reliable
- Future enhancement opportunity: Add pagination with offset/limit parameters
