# Plan 006: Flagged Images Cart Modal

## Objective
Create a modal/screen to view, manage, and export all flagged images.

## Implementation Steps

### 1. Create FlaggedImagesModal Component

Create `frontend/src/components/FlaggedImagesModal.svelte`:

```svelte
<script lang="ts">
    import { GetFlaggedImages, UpdateFlaggedImageNotes, UnflagImage } from '../../wailsjs/go/app/App';
    import { models } from '../../wailsjs/go/models';
    import FlagButton from './FlagButton.svelte';
    import ExportDialog from './ExportDialog.svelte';

    export let isOpen = $state(false);

    let flaggedImages = $state<models.FlaggedImage[]>([]);
    let isLoading = $state(false);
    let selectedImages = $state<Set<number>>(new Set());
    let showExportDialog = $state(false);
    let editingNotes = $state<Map<number, string>>(new Map());

    async function loadFlaggedImages() {
        isLoading = true;
        try {
            flaggedImages = await GetFlaggedImages();
        } catch (err) {
            console.error('Failed to load flagged images:', err);
        } finally {
            isLoading = false;
        }
    }

    function toggleSelection(imageId: number) {
        if (selectedImages.has(imageId)) {
            selectedImages.delete(imageId);
        } else {
            selectedImages.add(imageId);
        }
        selectedImages = selectedImages; // Trigger reactivity
    }

    function selectAll() {
        selectedImages = new Set(flaggedImages.map(f => f.image_file_id));
    }

    function deselectAll() {
        selectedImages = new Set();
    }

    async function saveNotes(imageFileId: number) {
        const notes = editingNotes.get(imageFileId) || '';
        try {
            await UpdateFlaggedImageNotes(imageFileId, notes);
            // Update local state
            const idx = flaggedImages.findIndex(f => f.image_file_id === imageFileId);
            if (idx >= 0) {
                flaggedImages[idx].notes = notes;
            }
        } catch (err) {
            console.error('Failed to save notes:', err);
        }
    }

    function handleUnflagged(event: CustomEvent) {
        const { imageFileId } = event.detail;
        flaggedImages = flaggedImages.filter(f => f.image_file_id !== imageFileId);
        selectedImages.delete(imageFileId);
        selectedImages = selectedImages;
    }

    function openExportDialog() {
        showExportDialog = true;
    }

    function handleExportComplete() {
        showExportDialog = false;
        // Optionally refresh the list
    }

    // Load images when modal opens
    $effect(() => {
        if (isOpen) {
            loadFlaggedImages();
        }
    });
</script>

{#if isOpen}
<div class="modal-overlay" onclick={() => isOpen = false}>
    <div class="modal-content" onclick={(e) => e.stopPropagation()}>
        <div class="modal-header">
            <h2>Flagged Images ({flaggedImages.length})</h2>
            <button class="close-button" onclick={() => isOpen = false}>×</button>
        </div>

        <div class="modal-toolbar">
            <div class="selection-controls">
                <button class="btn-secondary btn-sm" onclick={selectAll}>Select All</button>
                <button class="btn-secondary btn-sm" onclick={deselectAll}>Deselect All</button>
                <span class="selection-count">{selectedImages.size} selected</span>
            </div>

            <button
                class="btn-primary"
                onclick={openExportDialog}
                disabled={flaggedImages.length === 0}
            >
                Export Images ({selectedImages.size > 0 ? selectedImages.size : 'All'})
            </button>
        </div>

        <div class="modal-body">
            {#if isLoading}
                <div class="loading">Loading flagged images...</div>
            {:else if flaggedImages.length === 0}
                <div class="empty-state">
                    <p>No flagged images yet.</p>
                    <p class="text-sm text-gray-400">Flag images while browsing to save them here.</p>
                </div>
            {:else}
                <div class="flagged-images-grid">
                    {#each flaggedImages as flagged (flagged.id)}
                        <div class="flagged-image-card" class:selected={selectedImages.has(flagged.image_file_id)}>
                            <div class="image-checkbox">
                                <input
                                    type="checkbox"
                                    checked={selectedImages.has(flagged.image_file_id)}
                                    onchange={() => toggleSelection(flagged.image_file_id)}
                                />
                            </div>

                            <div class="image-preview">
                                <img
                                    src={`file://${flagged.image_file.thumbnail_path || flagged.image_file.full_path}`}
                                    alt={flagged.image_file.filename}
                                />
                            </div>

                            <div class="image-details">
                                <div class="image-filename" title={flagged.image_file.full_path}>
                                    {flagged.image_file.filename}
                                </div>

                                <div class="image-meta">
                                    <span class="meta-item">
                                        {flagged.image_file.width}×{flagged.image_file.height}
                                    </span>
                                    <span class="meta-item">
                                        {(flagged.image_file.file_size / 1024 / 1024).toFixed(2)} MB
                                    </span>
                                </div>

                                <div class="flagged-date">
                                    Flagged: {new Date(flagged.flagged_at).toLocaleDateString()}
                                </div>

                                <textarea
                                    class="notes-input"
                                    placeholder="Add notes..."
                                    value={editingNotes.get(flagged.image_file_id) ?? flagged.notes}
                                    oninput={(e) => editingNotes.set(flagged.image_file_id, e.currentTarget.value)}
                                    onblur={() => saveNotes(flagged.image_file_id)}
                                ></textarea>

                                <div class="image-actions">
                                    <FlagButton
                                        imageFileId={flagged.image_file_id}
                                        initialFlagged={true}
                                        size="sm"
                                        showLabel={true}
                                        on:unflagged={handleUnflagged}
                                    />
                                </div>
                            </div>
                        </div>
                    {/each}
                </div>
            {/if}
        </div>
    </div>
</div>
{/if}

{#if showExportDialog}
    <ExportDialog
        bind:isOpen={showExportDialog}
        selectedImageIds={selectedImages.size > 0 ? Array.from(selectedImages) : null}
        on:complete={handleExportComplete}
    />
{/if}

<style>
    .modal-overlay {
        position: fixed;
        top: 0;
        left: 0;
        right: 0;
        bottom: 0;
        background: rgba(0, 0, 0, 0.75);
        display: flex;
        align-items: center;
        justify-content: center;
        z-index: 1000;
    }

    .modal-content {
        background: #1f2937;
        border-radius: 0.5rem;
        width: 90vw;
        max-width: 1200px;
        max-height: 90vh;
        display: flex;
        flex-direction: column;
        box-shadow: 0 20px 25px -5px rgba(0, 0, 0, 0.5);
    }

    .modal-header {
        display: flex;
        justify-content: space-between;
        align-items: center;
        padding: 1.5rem;
        border-bottom: 1px solid #374151;
    }

    .modal-toolbar {
        display: flex;
        justify-content: space-between;
        align-items: center;
        padding: 1rem 1.5rem;
        border-bottom: 1px solid #374151;
        background: #111827;
    }

    .selection-controls {
        display: flex;
        gap: 0.5rem;
        align-items: center;
    }

    .modal-body {
        flex: 1;
        overflow-y: auto;
        padding: 1.5rem;
    }

    .flagged-images-grid {
        display: grid;
        grid-template-columns: repeat(auto-fill, minmax(300px, 1fr));
        gap: 1.5rem;
    }

    .flagged-image-card {
        background: #111827;
        border: 2px solid #374151;
        border-radius: 0.5rem;
        overflow: hidden;
        transition: all 0.2s;
        position: relative;
    }

    .flagged-image-card.selected {
        border-color: #3b82f6;
        box-shadow: 0 0 0 3px rgba(59, 130, 246, 0.1);
    }

    .image-checkbox {
        position: absolute;
        top: 0.5rem;
        left: 0.5rem;
        z-index: 10;
    }

    .image-checkbox input {
        width: 1.25rem;
        height: 1.25rem;
        cursor: pointer;
    }

    .image-preview {
        width: 100%;
        height: 200px;
        overflow: hidden;
        background: #000;
        display: flex;
        align-items: center;
        justify-content: center;
    }

    .image-preview img {
        max-width: 100%;
        max-height: 100%;
        object-fit: contain;
    }

    .image-details {
        padding: 1rem;
    }

    .image-filename {
        font-weight: 600;
        margin-bottom: 0.5rem;
        white-space: nowrap;
        overflow: hidden;
        text-overflow: ellipsis;
    }

    .image-meta {
        display: flex;
        gap: 1rem;
        font-size: 0.75rem;
        color: #9ca3af;
        margin-bottom: 0.5rem;
    }

    .flagged-date {
        font-size: 0.75rem;
        color: #fbbf24;
        margin-bottom: 0.75rem;
    }

    .notes-input {
        width: 100%;
        min-height: 60px;
        padding: 0.5rem;
        background: #1f2937;
        border: 1px solid #374151;
        border-radius: 0.25rem;
        color: #fff;
        font-size: 0.875rem;
        resize: vertical;
        margin-bottom: 0.75rem;
    }

    .notes-input:focus {
        outline: none;
        border-color: #3b82f6;
    }

    .close-button {
        background: none;
        border: none;
        font-size: 2rem;
        cursor: pointer;
        color: #9ca3af;
        line-height: 1;
    }

    .empty-state {
        text-align: center;
        padding: 3rem;
        color: #9ca3af;
    }

    .loading {
        text-align: center;
        padding: 3rem;
        color: #9ca3af;
    }
</style>
```

### 2. Wire Up Modal in Main App

In `frontend/src/App.svelte`:

```svelte
<script>
import FlaggedImagesModal from './components/FlaggedImagesModal.svelte';

let showFlaggedModal = $state(false);

function openFlaggedImagesModal() {
    showFlaggedModal = true;
}
</script>

<FlaggedImagesModal bind:isOpen={showFlaggedModal} />
```

## Testing Checklist
- [ ] Modal opens/closes correctly
- [ ] Displays all flagged images
- [ ] Can select/deselect individual images
- [ ] Select all/deselect all works
- [ ] Notes can be edited and saved
- [ ] Can unflag images from modal
- [ ] Export button shows correct count
- [ ] Grid layout responsive
- [ ] Scrolling works for many images

## Files to Create/Modify
- `frontend/src/components/FlaggedImagesModal.svelte` (new)
- `frontend/src/App.svelte` (modify)

## Completion Criteria
- Modal displays correctly
- All interactions working
- Notes editable
- Selection system functional
- Ready for export integration
