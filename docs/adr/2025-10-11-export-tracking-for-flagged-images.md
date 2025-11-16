# ADR: Export Tracking for Flagged Images

**Date**: 2025-10-11
**Status**: Implemented
**Commit**: 4d60b8c

## Context and Problem Statement

Users flag important images (photos of family, key moments) for export and safekeeping. Once exported, users needed to know which images had been successfully exported and where they were saved, without losing the flag status.

Previous behavior unflagged images after export, making it unclear which images had been processed.

## Decision

Added persistent export tracking to the `FlaggedImage` model:

1. **New fields**:
   - `ExportedAt` - Timestamp when image was exported
   - `ExportPath` - File path where image was exported to

2. **Behavior change**:
   - Export operations now mark images as exported instead of unflagging them
   - Flagged images retain flag status after export for audit trail
   - Users can see export status and location for each flagged image

3. **API additions**:
   - `GetFlaggedImageDetails` - Returns full export metadata
   - `MarkAsExported` - DAO method to update export status

## Consequences

### Positive
- Users have complete audit trail of exported images
- Can verify export location without re-exporting
- Flag status preserved for future reference
- Supports multiple exports of same image (tracks latest)

### Negative
- Additional database columns and migration required
- Slightly more complex UI logic (3 states vs 2)

### Neutral
- Frontend displays export status with visual indicators:
  - Yellow heart = flagged, not exported
  - Green checkmark = flagged and exported
  - Outline heart = not flagged
- Database migration #9 adds export tracking columns

## Implementation Notes

- Export tracking integrated with existing flag system
- Export path stored as relative or absolute based on user preference
- Timestamp uses standard Go time.Time serialization
- Frontend component `FlagButton.svelte` shows export status
