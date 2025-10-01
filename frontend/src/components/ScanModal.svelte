<script lang="ts">
    import { createEventDispatcher, onMount } from 'svelte';
    
    export let show: boolean;
    export let selectedFolder: string;
    export let onClose: () => void;
    export let onBrowse: () => void;
    export let onStart: () => void;

    const dispatch = createEventDispatcher<{
        close: void;
        browse: void;
        start: void;
    }>();
    let modalElement: HTMLDivElement;
    let inputElement: HTMLInputElement;

    function handleKeydown(event: KeyboardEvent) {
        if (event.key === 'Escape') {
            onClose();
        }
    }

    function handleOverlayClick(event: MouseEvent) {
        if (event.target === modalElement) {
            onClose();
        }
    }

    onMount(() => {
        if (show) {
            inputElement?.focus();
        }
    });

    $: if (show) {
        // Focus the input when modal opens
        setTimeout(() => inputElement?.focus(), 0);
    }
</script>

{#if show}
    <div 
        bind:this={modalElement}
        class="modal-overlay" 
        on:click={handleOverlayClick}
        on:keydown={handleKeydown}
        role="dialog"
        aria-modal="true"
        aria-label="Scan folder selection"
        tabindex="0"
        aria-describedby="modal-description"
    >
        <div 
            class="modal-content" 
            role="document"
            aria-labelledby="modal-title"
            aria-describedby="modal-description"
        >
            <h2 id="modal-title">Start New Scan</h2>
            <p id="modal-description" class="sr-only">
                Select a folder to scan for images
            </p>
            <div class="modal-body">
                <div class="folder-input-group">
                    <label for="folder-path" class="sr-only">Folder path to scan</label>
                    <input 
                        bind:this={inputElement}
                        type="text" 
                        id="folder-path" 
                        bind:value={selectedFolder}
                        placeholder="Enter folder path to scan..."
                        aria-required="true"
                        aria-label="Folder path to scan"
                    />
                    <button 
                        class="browse-button" 
                        on:click={onBrowse}
                        aria-label="Browse for folder"
                        type="button"
                    >
                        <span class="folder-icon" aria-hidden="true">📁</span>
                        Browse
                    </button>
                </div>
            </div>
            <div class="modal-actions">
                <button 
                    class="modal-button cancel" 
                    on:click={onClose}
                    aria-label="Cancel scan"
                    type="button"
                >
                    Cancel
                </button>
                <button 
                    class="modal-button confirm" 
                    on:click={onStart} 
                    disabled={!selectedFolder}
                    aria-label="Start scan"
                    type="button"
                >
                    Start Scan
                </button>
            </div>
        </div>
    </div>
{/if}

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
        z-index: 10000;
    }

    .modal-content {
        background-color: var(--color-bg-1);
        padding: 2rem;
        border-radius: 0.5rem;
        box-shadow: 0 2px 10px rgba(0, 0, 0, 0.1);
        width: 100%;
        max-width: 500px;
    }

    .modal-body {
        margin: 1.5rem 0;
    }

    .modal-body input {
        width: 100%;
        padding: 0.5rem;
        margin-top: 0.5rem;
        border: 1px solid var(--color-border);
        border-radius: 0.25rem;
        background-color: var(--color-bg-2);
        color: var(--color-text);
    }

    .modal-actions {
        display: flex;
        justify-content: flex-end;
        gap: 1rem;
    }

    .modal-button {
        padding: 0.5rem 1rem;
        border: none;
        border-radius: 0.25rem;
        cursor: pointer;
        transition: background-color 0.2s;
    }

    .modal-button.cancel {
        background-color: var(--color-bg-2);
        color: var(--color-text);
    }

    .modal-button.confirm {
        background-color: var(--color-accent);
        color: var(--color-bg-1);
    }

    .modal-button.confirm:disabled {
        opacity: 0.5;
        cursor: not-allowed;
    }

    .folder-input-group {
        display: flex;
        gap: 0.5rem;
        margin: 1rem 0;
    }

    .folder-input-group input {
        flex: 1;
        padding: 0.5rem;
        border: 1px solid var(--color-border);
        border-radius: 0.25rem;
        background-color: var(--color-bg-2);
        color: var(--color-text);
    }

    .browse-button {
        display: flex;
        align-items: center;
        gap: 0.5rem;
        padding: 0.5rem 1rem;
        background-color: var(--color-accent);
        color: var(--color-bg-1);
        border: none;
        border-radius: 0.25rem;
        cursor: pointer;
        transition: background-color 0.2s;
    }

    .browse-button:hover {
        background-color: var(--color-accent);
        opacity: 0.9;
    }

    .folder-icon {
        font-size: 1rem;
    }

    .sr-only {
        position: absolute;
        width: 1px;
        height: 1px;
        padding: 0;
        margin: -1px;
        overflow: hidden;
        clip: rect(0, 0, 0, 0);
        white-space: nowrap;
        border-width: 0;
    }
</style> 