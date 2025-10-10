# ADR-006: Flagged Images Frontend UI

**Date:** 2025-10-09
**Status:** Accepted

## Problem
Users need a comprehensive frontend interface to flag important images during duplicate review, manage their collection of flagged images, and safely export them before performing cleanup operations. The interface must be intuitive, responsive, and integrate seamlessly with the existing Wails application while supporting features like notes, batch operations, and export configuration.

## Decision
Implement a complete flagged images UI with four main Svelte 5 components:

1. **FlagButton.svelte** - Reusable flag/unflag toggle button
2. **FlaggedCountBadge.svelte** - Header badge showing flagged image count
3. **FlaggedImagesModal.svelte** - Full-featured modal for managing flagged images
4. **ExportDialog.svelte** - Configuration dialog for exporting images

All components integrated into the existing layout header with event-driven communication and Wails API bindings.

## Rationale

### Component Architecture
- **Reusable FlagButton:** Can be integrated into any view (comparison modal, image grids, cluster details) without duplication
- **Persistent Badge:** Always visible in header, provides quick access and status awareness
- **Dedicated Modal:** Separates flagging management from main workflows, avoiding UI clutter
- **Separate Export Dialog:** Export configuration is complex enough to warrant its own focused interface

### Technology Choices
- **Svelte 5 Runes ($state, $effect):** Latest reactive patterns for cleaner, more performant code
- **Event Dispatchers:** Loose coupling between components for flexibility
- **Wails Bindings:** Direct TypeScript-safe calls to Go backend
- **Optimistic Updates:** Immediate UI feedback improves perceived performance

### User Experience Design
- **Star Icon:** Universally understood metaphor for "favorite/important"
- **Yellow/Gold Color:** Clear visual distinction for flagged state
- **Grid Layout:** Efficient use of space for viewing many images
- **Inline Notes:** Edit without modal-in-modal complexity
- **Batch Selection:** Efficient management of multiple images
- **Export Preview:** Shows what will be exported before proceeding

## Consequences

### Benefits
- **Complete Feature Coverage:** Users can flag, manage, annotate, and export images entirely through the UI
- **Intuitive Workflow:** Star icon and badge paradigm are familiar from other applications
- **No Data Loss:** Export-before-delete workflow prevents accidental deletion of important images
- **Flexible Integration:** FlagButton can be added to any image view without code duplication
- **Type Safety:** Wails generates TypeScript bindings automatically from Go types
- **Real-time Updates:** Optimistic UI updates and effect hooks keep UI in sync
- **Responsive Design:** Grid layout adapts to different screen sizes
- **Dark Theme Support:** Uses CSS variables compatible with existing theme system

### Tradeoffs
- **Modal Complexity:** FlaggedImagesModal is a large component (~400 lines) that manages significant state
- **No Real-time Sync:** If multiple windows are open, flag changes don't propagate (acceptable for single-user desktop app)
- **Image Loading:** Thumbnails loaded individually, could be optimized with virtual scrolling for thousands of images
- **Notes Auto-save:** Fires on blur, which could lead to many API calls; acceptable trade-off for simplicity
- **No Drag-and-Drop:** Images can only be selected via checkboxes, not dragged to reorder
- **Memory Usage:** Loading all flagged images at once could be problematic with very large collections

### Future Enhancement Opportunities
- Virtual scrolling for large flagged collections
- Real-time sync via WebSocket or polling
- Drag-and-drop image reordering
- Advanced filtering and sorting
- Tag autocomplete and management
- Bulk notes editing
- Image preview lightbox

## Alternatives

### Alternative 1: Inline Flagging Only (No Modal)
**Rejected:** Would clutter the main interface and make it difficult to get an overview of all flagged images.

### Alternative 2: Separate "Flagged Images" Page/Route
**Rejected:** Modal approach is quicker to access (one click vs. navigation) and keeps context of current workflow.

### Alternative 3: Context Menu for Flag Actions
**Rejected:** Star button is more discoverable and requires fewer clicks than right-click menu.

### Alternative 4: Inline Export in Flagged Modal
**Rejected:** Export configuration is complex enough to warrant separate dialog, keeping flagged modal focused.

### Alternative 5: Combined Notes/Tags Modal
**Rejected:** Inline notes editing is more efficient for quick annotations. Separate modal adds friction.

### Alternative 6: React or Vue Instead of Svelte
**Rejected:** Project already uses Svelte; consistency is more valuable than framework features.

## Implementation Notes

### Component Files
- `frontend/src/components/FlagButton.svelte` - 122 lines
- `frontend/src/components/FlaggedCountBadge.svelte` - 74 lines
- `frontend/src/components/ExportDialog.svelte` - 429 lines
- `frontend/src/components/FlaggedImagesModal.svelte` - 448 lines
- `frontend/src/routes/+layout.svelte` - Updated with badge and modal integration

### API Integration
Uses existing Wails bindings from `frontend/wailsjs/go/app/App.js`:
- `FlagImage(imageFileID, notes, tags)` - Create flag
- `UnflagImage(imageFileID)` - Remove flag
- `IsFlagged(imageFileID)` - Check status
- `GetFlaggedImages()` - Retrieve all
- `UpdateFlaggedImageNotes(imageFileID, notes)` - Update notes
- `GetFlaggedImagesCount()` - Get count for badge
- `ExportFlaggedImages(path, preserveStructure, includeMetadata)` - Export images
- `ExportFlaggedImagesToDefault(includeMetadata)` - Export to default path
- `OpenDirectoryDialog()` - Browse for export folder

### State Management
- **Local State:** Each component manages its own state with Svelte 5 runes
- **Parent-Child Communication:** Event dispatchers for flagged/unflagged events
- **Effect Hooks:** Auto-refresh flag status and counts on mount
- **No Global Store:** Not needed for single-view workflows; simplifies implementation

### Styling Approach
- **Inline Styles:** Component-scoped CSS with Svelte style blocks
- **Dark Theme:** Uses CSS custom properties from existing theme system
- **Responsive Grid:** CSS Grid with `auto-fill` and `minmax(300px, 1fr)`
- **Transitions:** Subtle animations on hover and state changes
- **Accessibility:** ARIA labels, keyboard navigation support

### Testing Considerations
- Flag/unflag from button works correctly
- Badge count updates after flagging operations
- Modal opens/closes properly
- Notes save on blur
- Selection checkboxes work
- Export dialog configures correctly
- TypeScript types compile without errors

### Performance Notes
- Badge refresh could be optimized with polling or WebSocket for real-time updates
- Image grid could benefit from virtual scrolling with 100+ images
- Notes auto-save could be debounced to reduce API calls
- Thumbnail loading could be lazy-loaded for large collections

### Integration Points
Future flag button integration locations:
- ImageComparisonModal - During duplicate comparison
- ImagesGrid - In image browser views
- PotentialMatchGrid - In duplicate match reviews
- ClusterDetails - In duplicate cluster views

All integration points simply import `FlagButton.svelte` and pass `imageFileId` prop.

### Migration Path
No migration needed - this is a new feature. All API endpoints are new, no existing data affected.
