# Plan 007: Export Dialog Component

## Objective
Create dialog for exporting flagged images with folder selection and options.

## Implementation Steps

### 1. Create ExportDialog Component

Create `frontend/src/components/ExportDialog.svelte`:

```svelte
<script lang="ts">
    import {
        ExportFlaggedImages,
        ExportFlaggedImagesToDefault,
        GetDefaultExportPath,
        SelectDirectory
    } from '../../wailsjs/go/app/App';
    import { createEventDispatcher } from 'svelte';

    export let isOpen = $state(false);
    export let selectedImageIds: number[] | null = null; // null means all

    let exportPath = $state('');
    let useDefaultPath = $state(true);
    let includeMetadata = $state(true);
    let preserveStructure = $state(false);
    let isExporting = $state(false);
    let exportResults = $state<any>(null);
    let error = $state<string | null>(null);

    const dispatch = createEventDispatcher();

    async function loadDefaultPath() {
        try {
            const defaultPath = await GetDefaultExportPath();
            exportPath = defaultPath;
        } catch (err) {
            console.error('Failed to load default path:', err);
            exportPath = './flagged_exports';
        }
    }

    async function selectCustomFolder() {
        try {
            const selected = await SelectDirectory();
            if (selected) {
                exportPath = selected;
                useDefaultPath = false;
            }
        } catch (err) {
            console.error('Failed to select folder:', err);
        }
    }

    async function performExport() {
        isExporting = true;
        error = null;
        exportResults = null;

        try {
            let results;

            if (useDefaultPath) {
                results = await ExportFlaggedImagesToDefault(includeMetadata);
            } else {
                results = await ExportFlaggedImages(
                    exportPath,
                    preserveStructure,
                    includeMetadata
                );
            }

            exportResults = results;

            // Count successes
            const successCount = results.filter((r: any) => r.Success).length;

            if (successCount === results.length) {
                // All successful
                setTimeout(() => {
                    isOpen = false;
                    dispatch('complete', { results });
                }, 2000);
            }
        } catch (err: any) {
            error = err.message || 'Export failed';
            console.error('Export error:', err);
        } finally {
            isExporting = false;
        }
    }

    function handleClose() {
        if (!isExporting) {
            isOpen = false;
        }
    }

    // Load default path when dialog opens
    $effect(() => {
        if (isOpen) {
            loadDefaultPath();
        }
    });
</script>

{#if isOpen}
<div class="dialog-overlay" onclick={handleClose}>
    <div class="dialog-content" onclick={(e) => e.stopPropagation()}>
        <div class="dialog-header">
            <h3>Export Flagged Images</h3>
            {#if !isExporting}
                <button class="close-button" onclick={handleClose}>×</button>
            {/if}
        </div>

        <div class="dialog-body">
            {#if !exportResults}
                <div class="export-options">
                    <div class="option-group">
                        <label class="checkbox-label">
                            <input type="checkbox" bind:checked={useDefaultPath} />
                            <span>Use default export folder</span>
                        </label>

                        {#if useDefaultPath}
                            <div class="path-display">
                                <code>{exportPath}</code>
                            </div>
                        {:else}
                            <div class="path-selector">
                                <input
                                    type="text"
                                    bind:value={exportPath}
                                    placeholder="Select export folder..."
                                    readonly
                                    class="path-input"
                                />
                                <button
                                    class="btn-secondary"
                                    onclick={selectCustomFolder}
                                >
                                    Browse...
                                </button>
                            </div>
                        {/if}
                    </div>

                    <div class="option-group">
                        <label class="checkbox-label">
                            <input type="checkbox" bind:checked={includeMetadata} />
                            <span>Include metadata files (notes, tags, etc.)</span>
                        </label>
                    </div>

                    {#if !useDefaultPath}
                        <div class="option-group">
                            <label class="checkbox-label">
                                <input type="checkbox" bind:checked={preserveStructure} />
                                <span>Preserve directory structure</span>
                            </label>
                        </div>
                    {/if}

                    <div class="export-info">
                        {#if selectedImageIds}
                            <p>Exporting {selectedImageIds.length} selected image{selectedImageIds.length !== 1 ? 's' : ''}</p>
                        {:else}
                            <p>Exporting all flagged images</p>
                        {/if}
                    </div>

                    {#if error}
                        <div class="error-message">
                            {error}
                        </div>
                    {/if}
                </div>
            {:else}
                <div class="export-results">
                    <h4>Export Complete</h4>

                    <div class="results-summary">
                        <div class="summary-item success">
                            <span class="summary-label">Successful:</span>
                            <span class="summary-value">
                                {exportResults.filter((r: any) => r.Success).length}
                            </span>
                        </div>

                        <div class="summary-item error">
                            <span class="summary-label">Failed:</span>
                            <span class="summary-value">
                                {exportResults.filter((r: any) => !r.Success).length}
                            </span>
                        </div>
                    </div>

                    {#if exportResults.some((r: any) => !r.Success)}
                        <div class="failed-exports">
                            <h5>Failed Exports:</h5>
                            <ul>
                                {#each exportResults.filter((r: any) => !r.Success) as result}
                                    <li>
                                        <strong>{result.OriginalPath}</strong>
                                        <br />
                                        <span class="error-text">{result.Error}</span>
                                    </li>
                                {/each}
                            </ul>
                        </div>
                    {/if}

                    <p class="success-message">
                        Images exported to: <code>{exportPath}</code>
                    </p>
                </div>
            {/if}
        </div>

        <div class="dialog-footer">
            {#if !exportResults}
                <button
                    class="btn-secondary"
                    onclick={handleClose}
                    disabled={isExporting}
                >
                    Cancel
                </button>
                <button
                    class="btn-primary"
                    onclick={performExport}
                    disabled={isExporting || (!useDefaultPath && !exportPath)}
                >
                    {#if isExporting}
                        Exporting...
                    {:else}
                        Export Images
                    {/if}
                </button>
            {:else}
                <button class="btn-primary" onclick={handleClose}>
                    Close
                </button>
            {/if}
        </div>
    </div>
</div>
{/if}

<style>
    .dialog-overlay {
        position: fixed;
        top: 0;
        left: 0;
        right: 0;
        bottom: 0;
        background: rgba(0, 0, 0, 0.75);
        display: flex;
        align-items: center;
        justify-content: center;
        z-index: 1100;
    }

    .dialog-content {
        background: #1f2937;
        border-radius: 0.5rem;
        width: 90vw;
        max-width: 600px;
        box-shadow: 0 20px 25px -5px rgba(0, 0, 0, 0.5);
    }

    .dialog-header {
        display: flex;
        justify-content: space-between;
        align-items: center;
        padding: 1.5rem;
        border-bottom: 1px solid #374151;
    }

    .dialog-body {
        padding: 1.5rem;
        max-height: 60vh;
        overflow-y: auto;
    }

    .dialog-footer {
        display: flex;
        justify-content: flex-end;
        gap: 0.75rem;
        padding: 1.5rem;
        border-top: 1px solid #374151;
    }

    .export-options {
        display: flex;
        flex-direction: column;
        gap: 1.5rem;
    }

    .option-group {
        display: flex;
        flex-direction: column;
        gap: 0.75rem;
    }

    .checkbox-label {
        display: flex;
        align-items: center;
        gap: 0.5rem;
        cursor: pointer;
    }

    .path-display {
        padding: 0.75rem;
        background: #111827;
        border: 1px solid #374151;
        border-radius: 0.25rem;
    }

    .path-display code {
        color: #3b82f6;
        font-size: 0.875rem;
    }

    .path-selector {
        display: flex;
        gap: 0.5rem;
    }

    .path-input {
        flex: 1;
        padding: 0.5rem;
        background: #111827;
        border: 1px solid #374151;
        border-radius: 0.25rem;
        color: #fff;
    }

    .export-info {
        padding: 1rem;
        background: #111827;
        border-radius: 0.25rem;
        border-left: 3px solid #3b82f6;
    }

    .error-message {
        padding: 1rem;
        background: #7f1d1d;
        border-radius: 0.25rem;
        color: #fca5a5;
        border-left: 3px solid #dc2626;
    }

    .export-results {
        text-align: center;
    }

    .results-summary {
        display: flex;
        justify-content: center;
        gap: 2rem;
        margin: 1.5rem 0;
    }

    .summary-item {
        display: flex;
        flex-direction: column;
        gap: 0.5rem;
    }

    .summary-value {
        font-size: 2rem;
        font-weight: bold;
    }

    .summary-item.success .summary-value {
        color: #10b981;
    }

    .summary-item.error .summary-value {
        color: #ef4444;
    }

    .success-message {
        margin-top: 1.5rem;
        color: #10b981;
    }

    .failed-exports {
        margin-top: 1.5rem;
        text-align: left;
        background: #1f2937;
        padding: 1rem;
        border-radius: 0.25rem;
    }

    .failed-exports ul {
        list-style: none;
        padding: 0;
        margin-top: 0.5rem;
    }

    .failed-exports li {
        padding: 0.5rem 0;
        border-bottom: 1px solid #374151;
    }

    .failed-exports li:last-child {
        border-bottom: none;
    }

    .error-text {
        color: #ef4444;
        font-size: 0.875rem;
    }

    .close-button {
        background: none;
        border: none;
        font-size: 2rem;
        cursor: pointer;
        color: #9ca3af;
        line-height: 1;
    }
</style>
```

## Testing Checklist
- [ ] Dialog opens/closes correctly
- [ ] Default path loads correctly
- [ ] Can browse for custom folder
- [ ] Options persist during dialog session
- [ ] Export executes successfully
- [ ] Results display correctly
- [ ] Error handling works
- [ ] Can't close during export
- [ ] Auto-closes on success

## Files to Create/Modify
- `frontend/src/components/ExportDialog.svelte` (new)

## Completion Criteria
- Dialog component complete
- All export options functional
- Results display working
- Error handling robust
- UX smooth and intuitive
