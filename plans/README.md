# Implementation Plans: Smart Import & Export with Duplicate Prevention

## Overview

This set of plans implements a comprehensive import/export workflow for Photo Squirrel that ensures the user's photo library stays clean and deduplicated. The feature is designed with safety and transparency as top priorities.

## Core Concept: Baseline Folder

The **baseline folder** is the user's "clean" photo library - a curated, deduplicated collection that represents their organized photos. All import and export operations use this as a reference to prevent creating duplicates.

## Plan Sequence

### Plan 001: Baseline Folder & Database Schema
**Purpose:** Establish data structures for tracking baseline folders and import sessions
**Key Changes:**
- New tables: `baseline_scans`, `import_sessions`, `import_decisions`
- New models: `BaselineScan`, `ImportSession`, `ImportDecision`
- Enhanced `ScanPass` with `scan_type` field
- Configuration for baseline settings

**Dependencies:** None
**Estimated Effort:** 1-2 days

---

### Plan 002: External Storage Detection Service
**Purpose:** Monitor for SD cards and external drives insertion
**Key Changes:**
- Cross-platform storage monitor (Linux, macOS, Windows)
- Polling-based device detection
- Quick image scan to identify photo-containing media
- Event system for notifying app of new devices

**Dependencies:** None (standalone service)
**Estimated Effort:** 2-3 days

---

### Plan 003: Import Workflow with Deduplication
**Purpose:** Full import flow from external media with duplicate detection
**Key Changes:**
- `ImportService` for orchestrating import process
- Automatic baseline comparison
- User review interface for import decisions
- Selective import with progress tracking
- Date-based organization in target folder

**Dependencies:** Plans 001, 002
**Estimated Effort:** 3-4 days

---

### Plan 004: Export Deduplication System
**Purpose:** Prevent creating duplicates when exporting flagged images
**Key Changes:**
- Export history tracking
- Duplicate checking before export (by hash)
- Baseline verification
- User control over duplicate handling (skip/overwrite/rename)
- Export preview with duplicate warnings

**Dependencies:** Plan 001
**Estimated Effort:** 2-3 days

---

### Plan 005: Frontend Integration & UX
**Purpose:** Cohesive user experience tying all features together
**Key Changes:**
- Welcome wizard for first-time setup
- Real-time device insertion notifications
- Enhanced import review grid
- Baseline folder management UI
- Settings and preferences

**Dependencies:** Plans 001, 002, 003, 004
**Estimated Effort:** 3-4 days

---

## Total Estimated Effort
**11-16 days** of focused development

## Implementation Order

We recommend implementing in sequence (001 → 002 → 003 → 004 → 005) because:
1. Database schema must exist before business logic
2. Storage detection can be developed/tested independently
3. Import workflow depends on both database and storage detection
4. Export deduplication builds on baseline concept
5. Frontend ties everything together

However, Plans 002 and 004 can be developed in parallel with other work if desired.

## Testing Strategy

Each plan includes its own testing checklist. Overall integration testing should cover:

### End-to-End Scenarios
1. **First-time setup**: User sets baseline folder
2. **SD card import**: Insert card → notification → review → selective import
3. **Duplicate prevention**: Import from card with duplicates → verify skipping
4. **Export protection**: Export flagged images → verify no duplicates created
5. **Re-import prevention**: Import same images again → verify detection

### Edge Cases
- Empty baseline folder
- Baseline folder with no images
- External drive with no images
- Large imports (1000+ images)
- Network drives as baseline
- Corrupted image files
- Interrupted imports/exports
- Multiple devices simultaneously

## Safety Considerations

This feature is designed with extreme caution because the user's primary concern is **not losing important photos** (especially family photos, key moments, etc.).

### Safety Measures Implemented
1. **Separation over deletion**: Duplicates moved to separate location, not deleted
2. **User review required**: Import shows what will happen before executing
3. **Default to safe**: Auto-select unique images, require review for duplicates
4. **Clear warnings**: Show exact matches before skipping
5. **Undo capability**: Export history allows tracking what was exported where
6. **Transparency**: Always show counts, paths, and reasons

### Risk Mitigation
- Never automatically delete files
- Always preserve originals during imports
- Provide clear visual feedback for all actions
- Allow user to override all automatic decisions
- Maintain audit trail (export history, import decisions)

## Future Enhancements

Ideas for v2 (not in current plans):

1. **Incremental baseline updates**: Auto-scan baseline folder for changes
2. **Smart organization**: ML-based folder suggestions (by people, events, locations)
3. **Cloud integration**: Support for iCloud, Google Photos as baseline
4. **Conflict resolution**: Advanced UI for reviewing near-duplicates
5. **Batch operations**: Import from multiple devices in one session
6. **Export sync mode**: Keep export folder in sync with baseline
7. **Mobile companion**: Import from phone via WiFi
8. **Backup verification**: Ensure backup drives match baseline

## Database Migration Strategy

All plans that modify the database include migration files. Migrations should:
- Support both up and down
- Be idempotent (safe to run multiple times)
- Include data migration for existing installs
- Preserve existing scan data

**Migration order:**
1. Plan 001: Add baseline and import tables
2. Plan 004: Add export tracking tables

## Configuration

New configuration options introduced:

```yaml
baseline:
  folder_path: "/Users/me/Photos"
  auto_compare: true
  duplicate_threshold: 85.0

storage:
  poll_interval: 5s
  auto_notify: true

import:
  default_organization: "date"  # date, flat, preserve
  date_format: "2006/01-January"

export:
  check_duplicates: true
  duplicate_action: "skip"  # skip, overwrite, rename
  check_baseline: true
```

## Rollout Recommendations

1. **Alpha**: Internal testing with small libraries (<1000 images)
2. **Beta**: Selected users with diverse setups (Mac/Windows/Linux, various baseline sizes)
3. **Production**: Gradual rollout with feature flag

## Success Metrics

How to measure if this feature is successful:

1. **Adoption**: % of users who configure baseline folder
2. **Usage**: Number of imports performed via device detection
3. **Effectiveness**: % of duplicates prevented in exports
4. **Safety**: Zero reports of lost photos
5. **User satisfaction**: Feedback on import/export workflow

## Questions for Review

Before starting implementation, please confirm:

1. ✅ Is the baseline folder concept clear and aligned with your vision?
2. ✅ Is the polling interval (5 seconds) acceptable for device detection?
3. ✅ Should we support multiple baseline folders or just one?
4. ✅ Date-based organization format (YYYY/MM-Month) acceptable?
5. ✅ Should exact duplicates (100% confidence) be auto-skipped or still require review?
6. ✅ Is the phased implementation order correct?

---

## Getting Started

Once you approve these plans:

1. Create a feature branch: `git checkout -b feature/smart-import-export`
2. Start with Plan 001 (database schema)
3. Commit each plan as it completes
4. Create ADRs as you finish major components
5. Delete plan files as they're completed

## Questions?

If anything is unclear or you'd like to adjust the approach, please let me know before we begin implementation!
