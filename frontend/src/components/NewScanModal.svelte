<script lang="ts">
    import { OpenDirectoryDialog } from '../../wailsjs/go/app/App.js';
    import LearnMore from './LearnMore.svelte';

    export let selectedFolder: string;
    export let onClose: () => void;
    export let onStart: (sizeThreshold?: number, enableClassification?: boolean) => void;
    
    let sizeThreshold: number = 100000; // Default value
    let useCustomSizeThreshold = false;
    let enableClassification = false;

    async function browseFolder() {
        try {
            const result = await OpenDirectoryDialog();
            if (result) {
                selectedFolder = result;
                console.log('Selected folder:', selectedFolder);
            }
        } catch (err) {
            console.error('Error selecting directory:', err);
        }
    }
</script>

<div 
    class="modal-overlay" 
    on:click={(e) => e.target === e.currentTarget && onClose()} 
    on:keydown={(e) => e.key === 'Escape' && onClose()}
    role="dialog"
    aria-modal="true"
    aria-label="Scan folder selection"
    tabindex="0"
>
    <div 
        class="modal-content" 
        role="document"
        aria-labelledby="modal-title"
    >
        <h2 id="modal-title" class="text-xl font-bold mb-4">📁 Scan Folder for Images</h2>
        <p class="text-sm text-gray-600 dark:text-gray-300 mb-6">Find duplicates and organize your photos automatically</p>
        <div class="modal-body">
            <div class="folder-input-group">
                <label for="folder-path" class="sr-only">Folder path to scan</label>
                <input
                    type="text"
                    id="folder-path"
                    bind:value={selectedFolder}
                    placeholder="Choose a folder containing images..."
                    aria-required="true"
                />
                <button 
                    class="browse-button" 
                    on:click={browseFolder}
                    aria-label="Browse for folder"
                >
                    <span class="folder-icon" aria-hidden="true">📁</span>
                    Browse
                </button>
            </div>
            
            <div class="size-threshold-group">
                <label class="checkbox-label">
                    <input
                        type="checkbox"
                        bind:checked={useCustomSizeThreshold}
                        aria-label="Set minimum file size"
                    />
                    <span>Set minimum file size</span>
                    <LearnMore topic="file-size-threshold" position="bottom" />
                </label>

                {#if useCustomSizeThreshold}
                    <div class="size-input-group">
                        <label for="size-threshold" class="sr-only">Minimum file size in bytes</label>
                        <input
                            type="number"
                            id="size-threshold"
                            bind:value={sizeThreshold}
                            placeholder="File size in bytes"
                            min="0"
                            aria-required="true"
                        />
                        <span class="size-hint">bytes (skip files smaller than this)</span>
                    </div>
                {/if}
            </div>

            <div class="classification-group">
                <label class="checkbox-label">
                    <input
                        type="checkbox"
                        bind:checked={enableClassification}
                        aria-label="Enable AI categorization"
                    />
                    <span>🤖 Enable AI categorization</span>
                    <LearnMore topic="ai-classification" position="bottom" />
                </label>
                <p class="classification-hint">
                    Automatically sorts images as photos, screenshots, logos, documents, and more
                </p>
            </div>
        </div>
        <div class="modal-actions">
            <button 
                class="modal-button cancel" 
                on:click={onClose}
                aria-label="Cancel scan"
            >
                Cancel
            </button>
            <button
                class="modal-button confirm"
                on:click={() => onStart(useCustomSizeThreshold ? sizeThreshold : undefined, enableClassification)}
                disabled={!selectedFolder}
                aria-label="Analyze folder for images"
            >
                📊 Analyze Folder
            </button>
        </div>
    </div>
</div>

<style>
    .modal-overlay {
        position: fixed;
        top: 0;
        left: 0;
        right: 0;
        bottom: 0;
        background-color: rgba(0, 0, 0, 0.5);
        display: flex;
        justify-content: center;
        align-items: center;
        z-index: 1000;
    }

    .modal-content {
        background-color: var(--color-bg-1, #ffffff);
        padding: 2rem;
        border-radius: 0.5rem;
        box-shadow: 0 2px 10px rgba(0, 0, 0, 0.1);
        width: 100%;
        max-width: 500px;
    }

    .modal-body {
        margin: 1.5rem 0;
    }

    .folder-input-group {
        display: flex;
        gap: 0.5rem;
        margin: 1rem 0;
    }

    .folder-input-group input {
        flex: 1;
        padding: 0.5rem;
        border: 1px solid var(--color-border, #e2e8f0);
        border-radius: 0.25rem;
        background-color: var(--color-bg-2, #f8fafc);
        color: var(--color-text, #1a1a1a);
    }

    .browse-button {
        display: flex;
        align-items: center;
        gap: 0.5rem;
        padding: 0.5rem 1rem;
        background-color: var(--color-accent, #8a2be2);
        color: white;
        border: none;
        border-radius: 0.25rem;
        cursor: pointer;
        transition: background-color 0.2s;
    }

    .browse-button:hover {
        opacity: 0.9;
    }

    .folder-icon {
        font-size: 1rem;
    }

    .size-threshold-group {
        margin: 1rem 0;
        padding: 1rem;
        border: 1px solid var(--color-border, #e2e8f0);
        border-radius: 0.25rem;
        background-color: var(--color-bg-2, #f8fafc);
    }

    .checkbox-label {
        display: flex;
        align-items: center;
        gap: 0.5rem;
        cursor: pointer;
        font-size: 0.875rem;
        color: var(--color-text, #1a1a1a);
    }

    .checkbox-label span {
        flex: 1;
    }

    .checkbox-label input[type="checkbox"] {
        margin: 0;
    }

    .size-input-group {
        margin-top: 0.75rem;
        display: flex;
        align-items: center;
        gap: 0.5rem;
    }

    .size-input-group input {
        flex: 1;
        padding: 0.5rem;
        border: 1px solid var(--color-border, #e2e8f0);
        border-radius: 0.25rem;
        background-color: var(--color-bg-1, #ffffff);
        color: var(--color-text, #1a1a1a);
    }

    .size-hint {
        font-size: 0.75rem;
        color: var(--color-text-muted, #6b7280);
        white-space: nowrap;
    }

    .classification-group {
        margin: 1rem 0;
        padding: 1rem;
        border: 1px solid var(--color-border, #e2e8f0);
        border-radius: 0.25rem;
        background-color: var(--color-bg-2, #f8fafc);
    }

    .classification-hint {
        margin-top: 0.5rem;
        font-size: 0.75rem;
        color: var(--color-text-muted, #6b7280);
        line-height: 1.4;
    }

    .modal-actions {
        display: flex;
        justify-content: flex-end;
        gap: 1rem;
        margin-top: 2rem;
    }

    .modal-button {
        padding: 0.5rem 1rem;
        border-radius: 0.25rem;
        border: none;
        cursor: pointer;
        transition: background-color 0.2s;
    }

    .modal-button.cancel {
        background-color: var(--color-bg-2, #f8fafc);
        color: var(--color-text, #1a1a1a);
    }

    .modal-button.confirm {
        background-color: var(--color-accent, #8a2be2);
        color: white;
    }

    .modal-button:hover {
        opacity: 0.9;
    }

    .modal-button:disabled {
        opacity: 0.5;
        cursor: not-allowed;
    }
</style>
