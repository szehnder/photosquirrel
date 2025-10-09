# ADR-002: Flagged Images Database Schema

**Date:** 2025-10-09
**Status:** Accepted

## Problem
Users need a way to mark important images (family photos, special moments, etc.) during duplicate review to ensure they are never lost. The application needs to store which images are flagged, when they were flagged, and allow users to add notes and tags for context. This data must persist across sessions and survive database operations like duplicate cleanup.

## Decision
Implement a dedicated `flagged_images` table with the following structure:
- Foreign key relationship to `image_files` with CASCADE DELETE
- Unique constraint on `image_file_id` (one flag per image)
- Notes field (TEXT) for user annotations
- Tags field (TEXT) storing JSON array as string
- Timestamp tracking (flagged_at, created_at, updated_at)
- Indexes on flagged_at and image_file_id for performance

Database migration v7 creates this table and relationships.

## Rationale
- **Separate table approach:** Keeps flagging data isolated from core image metadata, allowing independent evolution and easier querying
- **CASCADE DELETE:** Ensures referential integrity - if an image is truly deleted from the system, its flag should also be removed
- **Unique constraint:** Prevents duplicate flags on the same image, simplifying logic
- **JSON tags in TEXT field:** Balances flexibility with simplicity; avoids separate tags table while maintaining structure
- **Timestamp fields:** Enables sorting by flag date and tracking when users marked images
- **Indexes:** Optimizes common queries (get all flagged images, check if image is flagged)

## Consequences
- **Benefits:**
  - Clear separation of concerns between image data and flagging metadata
  - Simple querying: "give me all flagged images" is a single table scan
  - Automatic cleanup via CASCADE DELETE prevents orphaned flags
  - Flexible notes and tags support without complex schema
  - Efficient lookups with proper indexing
  - Supports future features like "flag history" or "flag reasons"

- **Tradeoffs:**
  - Tags stored as JSON strings require marshaling/unmarshaling in application code
  - Can't query individual tags efficiently with SQL (would need separate table or JSON column type)
  - No built-in tag validation at database level
  - Extra JOIN required to get flagged images with full image details

## Alternatives
- **Add is_flagged boolean to image_files table:** Simpler but doesn't support notes, tags, or timestamp tracking; can't track when images were flagged
- **Separate tags table with many-to-many relationship:** More normalized but adds complexity for a feature that may use tags lightly
- **JSON column type for tags:** More queryable but SQLite's JSON support is limited compared to PostgreSQL; adds complexity
- **Document store (MongoDB) for flags:** Overkill for this feature; would require dual database management

## Implementation Notes
- Migration file: `pkg/database/migrations.go` (version 7)
- Model: `pkg/models/flagged_image.go`
- DAO interface: `pkg/interfaces/dao.go` - `FlaggedImageDAO`
- DAO implementation: `pkg/dao/sqlite/flagged_image_dao.go`
- Tags encoding: JSON marshal/unmarshal using Go's `encoding/json`
- Created indexes:
  - `idx_flagged_images_flagged_at` - for chronological sorting
  - `idx_flagged_images_image_file_id` - for fast lookups
- UNIQUE constraint on `image_file_id` enforced at database level
