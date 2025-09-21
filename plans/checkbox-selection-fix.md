# Checkbox Selection Fix - Technical Implementation Plan

## Problem Analysis

### Root Causes Identified

1. **Svelte Set Reactivity Issue**
   - JavaScript Sets don't trigger Svelte reactivity when mutated in-place
   - `selectedImages.add()` and `selectedImages.delete()` don't cause UI updates
   - Assignment `selectedImages = selectedImages` is a workaround but unreliable

2. **Table Re-rendering Strategy Issues**
   - Using `{#key}` forces complete table recreation
   - Loses DOM state (checkbox checked status)
   - Causes flickering and poor user experience

3. **Event Handling Conflicts**
   - Manual DOM manipulation fights with Svelte's reactivity
   - Event delegation through string HTML templates
   - Timing issues between DOM updates and Svelte updates

4. **Missing Selection Data Model**
   - No "selected" property in table data for sorting
   - Selection state exists separately from table data
   - Can't sort by selection status

## Comprehensive Solution

### 1. Custom Svelte Store for Selections

**File**: `/frontend/src/stores/imageSelection.ts`

```typescript
interface SelectionStore {
  subscribe: (callback: (selections: Set<number>) => void) => void;
  select: (imageId: number) => void;
  deselect: (imageId: number) => void;
  toggle: (imageId: number) => void;
  selectAll: (imageIds: number[]) => void;
  deselectAll: () => void;
  isSelected: (imageId: number) => boolean;
  getSelectedIds: () => number[];
  getCount: () => number;
  clear: () => void;
}
```

**Benefits**:
- Proper Svelte reactivity
- Centralized selection logic
- Immutable updates trigger UI changes
- O(1) lookup performance

### 2. Enhanced Data Model

**Approach**: Augment table data with selection state
```typescript
type ImageWithSelection = models.ImageFile & {
  selected: boolean;
};
```

**Benefits**:
- Selection status can be sorted like any other column
- Reactive updates when selection store changes
- Clean separation of concerns

### 3. Proper Event Handling

**Replace**: Manual DOM manipulation and event delegation
**With**: Svelte's two-way binding and reactive events

```svelte
<input
  type="checkbox"
  checked={image.selected}
  on:change={(e) => selectionStore.toggle(image.ID)}
  class="checkbox"
/>
```

**Benefits**:
- No DOM timing conflicts
- Proper Svelte reactivity
- Cleaner, more maintainable code

### 4. Stable Table Rendering

**Remove**: `{#key}` block that forces recreation
**Replace**: Natural Svelte reactivity with stable table instance

**Benefits**:
- Preserves DOM state during operations
- Better performance
- No flickering or jarring updates

## Implementation Steps

### Step 1: Create Selection Store
- Design store interface with proper methods
- Implement immutable updates for reactivity
- Add helper methods for common operations
- Export singleton instance

### Step 2: Modify ImagesGrid Component
- Import and initialize selection store
- Create reactive data with selection state
- Replace Set-based selection logic
- Remove {#key} block and manual DOM manipulation
- Implement proper event handlers

### Step 3: Update TanStackTable Component
- Remove table recreation on every prop change
- Use stable table instance with reactive data
- Improve column definition stability
- Ensure proper checkbox rendering

### Step 4: Add Selection Sorting
- Add virtual "selected" column to table
- Implement sorting logic for selection status
- Ensure selections persist across all operations

## Testing Checklist

### Individual Selection Tests
- [ ] Click individual checkbox → "Classify Selected" button appears
- [ ] Select multiple individual items → button shows correct count
- [ ] Deselect individual items → button disappears when count = 0
- [ ] Select/deselect during different UI states

### Persistence Tests
- [ ] Select items → sort by filename → selections preserved
- [ ] Select items → sort by date → selections preserved
- [ ] Select items → sort by classification → selections preserved
- [ ] Select items → sort by selection (asc/desc) → selections grouped correctly
- [ ] Select items → filter unclassified → selections updated appropriately
- [ ] Select items → change pages → selections maintained

### Bulk Operations Tests
- [ ] Select All → all visible items selected
- [ ] Deselect All → no items selected
- [ ] Select All → sort → all items still selected
- [ ] Select All → filter → appropriate items selected

### Edge Cases
- [ ] Empty table → no errors
- [ ] Single item table → selection works
- [ ] Large datasets → performance acceptable
- [ ] Rapid clicking → no race conditions

## Success Criteria

1. **Individual Selection**: Clicking any checkbox immediately shows classify button
2. **Sort Persistence**: Selections survive all sorting operations
3. **Selection Sorting**: Can sort by selected status to group items
4. **Performance**: No flickering, smooth UI updates
5. **Reliability**: Predictable behavior in all scenarios

## Files Modified

1. `/plans/checkbox-selection-fix.md` (this file)
2. `/frontend/src/stores/imageSelection.ts` (new)
3. `/frontend/src/components/ImagesGrid.svelte` (major refactor)
4. `/frontend/src/components/TanStackTable.svelte` (stability improvements)

## Notes for Future Maintenance

- Selection state is now centralized in the store
- All selection operations should go through store methods
- The store handles reactivity, components just consume
- Adding new selection features should extend the store
- Table re-rendering is now minimal and efficient