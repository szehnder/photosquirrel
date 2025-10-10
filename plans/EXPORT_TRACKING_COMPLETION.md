# Export Tracking Feature - Completion Tasks

## Current Status

✅ **Backend Implementation Complete** (Committed: 4d60b8c)

The backend infrastructure for tracking exported flagged images is fully implemented:

- FlaggedImage model has `ExportedAt` and `ExportPath` fields
- Database migration #9 adds export tracking columns
- `MarkAsExported` DAO method implemented
- Export service marks images as exported instead of unflagging
- `GetFlaggedImageDetails` API method available
- Frontend export dialogs updated to not unflag images

## Remaining Frontend Tasks

### 1. Update FlagButton Component to Show Export Status

**File**: `frontend/src/components/FlagButton.svelte`

**Current Behavior**: Shows filled heart for flagged images, outline heart for unflagged

**Desired Behavior**:
- Show filled heart (yellow) for flagged but not exported
- Show green checkmark for flagged and exported
- Show outline heart for unflagged

**Implementation Steps**:

1. Import the new `GetFlaggedImageDetails` method:
   ```typescript
   import { FlagImage, UnflagImage, IsFlagged, GetFlaggedImageDetails } from '../../wailsjs/go/app/App';
   ```

2. Add state for export status:
   ```typescript
   let exportedAt = $state<string | null>(null);
   let exportPath = $state<string | null>(null);
   ```

3. Update the `$effect` to fetch full details:
   ```typescript
   $effect(() => {
       GetFlaggedImageDetails(imageFileId).then(flagged => {
           if (flagged) {
               isFlagged = true;
               exportedAt = flagged.exported_at;
               exportPath = flagged.export_path;
           } else {
               isFlagged = false;
               exportedAt = null;
               exportPath = null;
           }
       }).catch(() => {
           isFlagged = false;
           exportedAt = null;
           exportPath = null;
       });
   });
   ```

4. Update the button rendering to show checkmark for exported images:
   ```svelte
   {:else if isFlagged && exportedAt}
       <!-- Green checkmark for exported images -->
       <svg viewBox="0 0 24 24" fill="currentColor">
           <path d="M9 16.17L4.83 12l-1.42 1.41L9 19 21 7l-1.41-1.41z"/>
       </svg>
   {:else if isFlagged}
       <!-- Yellow heart for favorited but not exported -->
       <svg viewBox="0 0 24 24" fill="currentColor">
           <path d="M12 21.35l-1.45-1.32C5.4 15.36 2 12.28 2 8.5 2 5.42 4.42 3 7.5 3c1.74 0 3.41.81 4.5 2.09C13.09 3.81 14.76 3 16.5 3 19.58 3 22 5.42 22 8.5c0 3.78-3.4 6.86-8.55 11.54L12 21.35z"/>
       </svg>
   ```

5. Add CSS class for exported state:
   ```css
   .flag-button.exported {
       color: #10b981; /* green */
   }
   ```

6. Update the class binding:
   ```svelte
   <button
       class="flag-button {sizeClasses[size]}"
       class:flagged={isFlagged && !exportedAt}
       class:exported={isFlagged && exportedAt}
       class:loading={isLoading}
       ...
   >
   ```

### 2. Add Tooltip with Export Information

**Implementation Steps**:

1. Update the title attribute to show export info:
   ```svelte
   <button
       ...
       title={
           exportedAt
               ? `Exported on ${new Date(exportedAt).toLocaleDateString()} to ${exportPath}`
               : isFlagged
                   ? 'Remove from favorites'
                   : 'Add to favorites'
       }
   >
   ```

2. Consider adding a more sophisticated tooltip component if needed (optional enhancement):
   - Create a `Tooltip.svelte` component
   - Use it to show formatted export date and clickable path
   - Allow clicking path to open in file manager

### 3. Update Label Text

Update the label to reflect export status:

```svelte
{#if showLabel}
    <span class="flag-label">
        {#if exportedAt}
            Exported
        {:else if isFlagged}
            Favorited
        {:else}
            Favorite
        {/if}
    </span>
{/if}
```

### 4. Handle "Unfavorite" for Exported Images

Decision needed: Should users be able to unflag exported images?

**Option A**: Allow unflagging (current behavior)
- Just call UnflagImage as usual
- Clears the export tracking data

**Option B**: Prevent unflagging of exported images
- Show confirmation dialog: "This image was exported. Remove from favorites anyway?"
- Or disable the unflag action entirely

**Option C**: Keep export history in separate table
- Create `export_history` table
- Move export tracking out of `flagged_images`
- Allow unflagging while preserving export history

## Testing Checklist

### Manual Testing Steps

1. **Flag an image** - Verify yellow heart appears
2. **Export flagged images** - Use "Export Images" feature
3. **Check FlagButton** - Verify it shows green checkmark after export
4. **Hover tooltip** - Verify export date and path shown
5. **Unflag exported image** - Test unflag behavior (per chosen option above)
6. **Re-flag previously exported** - Verify it goes back to yellow heart
7. **Export again** - Verify export timestamp updates

### Database Verification

Check that the migration runs correctly:

```sql
-- Check schema
PRAGMA table_info(flagged_images);

-- Check data
SELECT id, image_file_id, flagged_at, exported_at, export_path
FROM flagged_images
WHERE exported_at IS NOT NULL;
```

### Edge Cases to Test

- [ ] Flag → Export → Unflag → Re-flag: Should reset export status
- [ ] Export with no flagged images: Should show appropriate message
- [ ] Export failure: Should not mark as exported
- [ ] Partial export success: Only successful exports marked
- [ ] Database migration on existing data: Verify no data loss

## Files Modified in This Feature

### Backend
- ✅ `pkg/models/flagged_image.go` - Added export fields
- ✅ `pkg/database/migrations.go` - Migration #9
- ✅ `pkg/dao/sqlite/flagged_image_dao.go` - MarkAsExported method
- ✅ `pkg/interfaces/dao.go` - Interface update
- ✅ `pkg/services/export_service.go` - Mark instead of unflag
- ✅ `pkg/app/app.go` - GetFlaggedImageDetails method

### Frontend
- ✅ `frontend/src/components/ExportDialog.svelte` - Removed unflag calls
- ✅ `frontend/src/components/FlaggedImagesModal.svelte` - Refresh instead of remove
- ✅ `frontend/src/components/PotentialMatchGrid.svelte` - Fixed blue text (unrelated)
- ⏳ `frontend/src/components/FlagButton.svelte` - **PENDING UPDATES**

## Future Enhancements (Optional)

### Export History View
Add a dedicated "Export History" page showing:
- All exported images with dates
- Export locations
- Ability to re-export to different location
- Bulk operations on exported sets

### Export Collections
Allow grouping exports into named collections:
- "Vacation 2024"
- "Project Screenshots"
- Organize exports by purpose rather than just date

### Export Status Filter
Add filter to Favorites modal:
- "Show All"
- "Not Exported"
- "Exported"

This would help users see which favorites still need to be exported.

## Notes

- The current implementation keeps images in favorites after export
- Users can still manually unflag exported images if desired
- Export path stores the destination folder, not individual file paths
- Multiple exports update the timestamp to the most recent export

## Related Commits

- `4d60b8c` - feat: Track flagged image exports with timestamp and path
- Previous commits implementing favorites feature

---

**Last Updated**: 2025-10-10
**Status**: Backend complete, frontend FlagButton updates pending
