<script lang="ts">
import { models } from '../../wailsjs/go/models';
import { formatFileSize } from '../lib/utils';
import { GetImageThumbnail } from '../../wailsjs/go/app/App.js';
import { onMount } from 'svelte';
import FlagButton from './FlagButton.svelte';

let { image, onClose }: {
    image: models.ImageFile;
    onClose: () => void;
} = $props();

let thumbnailData: string | null = null;
let loadingThumbnail = false;
let thumbnailError = false;
let showFullSizeModal = false;

function formatDate(dateStr: string): string {
    try {
        const date = new Date(dateStr);
        if (isNaN(date.getTime())) {
            return 'Invalid date';
        }
        return `${date.toLocaleDateString()} at ${date.toLocaleTimeString()}`;
    } catch (e) {
        return 'Invalid date';
    }
}

function formatClassification(classification: string | null | undefined): string {
    if (!classification) return 'Not classified';
    return classification.split(',').map(cat => cat.trim()).join(', ');
}

onMount(() => {
    // Try to load thumbnail if not already available
    if (!image.thumbnail || image.thumbnail.length === 0) {
        loadingThumbnail = true;
        GetImageThumbnail(image.ID)
            .then((thumbnail: string) => {
                thumbnailData = thumbnail;
                loadingThumbnail = false;
            })
            .catch((error: unknown) => {
                console.error('Failed to load thumbnail:', error);
                thumbnailError = true;
                loadingThumbnail = false;
            });
    }
});
</script>

<div
    class="modal-overlay"
    on:click={(e) => e.target === e.currentTarget && onClose()}
    on:keydown={(e) => e.key === 'Escape' && onClose()}
    role="presentation"
>
    <div
        class="modal-content image-details-modal"
        role="dialog"
        aria-modal="true"
        aria-labelledby="modal-title"
        tabindex="-1"
    >
        <!-- Header with title and buttons -->
        <div class="modal-header">
            <h3 id="modal-title" class="modal-title">Image Details</h3>
            <div class="header-buttons">
                <div class="flag-button-wrapper">
                    <FlagButton imageFileId={image.ID} size="lg" />
                </div>
                <button
                    class="close-button"
                    on:click={onClose}
                    aria-label="Close modal"
                >
                    <svg class="w-6 h-6" fill="none" stroke="currentColor" stroke-width="2" viewBox="0 0 24 24">
                        <path stroke-linecap="round" stroke-linejoin="round" d="M6 18L18 6M6 6l12 12"/>
                    </svg>
                </button>
            </div>
        </div>

        <!-- Content -->
        <div class="modal-body">
            <div class="thumbnail-container">
                {#if image.thumbnail && image.thumbnail.length > 0}
                    <img src={`data:image/jpeg;base64,${btoa(String.fromCharCode(...image.thumbnail))}`} alt={image.filename} class="thumbnail-image" />
                    <button
                        class="zoom-button"
                        on:click={() => showFullSizeModal = true}
                        title="View full size"
                    >
                        <svg class="w-5 h-5" fill="none" stroke="currentColor" stroke-width="2" viewBox="0 0 24 24">
                            <path stroke-linecap="round" stroke-linejoin="round" d="M21 21l-6-6m2-5a7 7 0 11-14 0 7 7 0 0114 0zM10 7v3m0 0v3m0-3h3m-3 0H7"></path>
                        </svg>
                    </button>
                {:else if thumbnailData}
                    <img src={`data:image/jpeg;base64,${thumbnailData}`} alt={image.filename} class="thumbnail-image" />
                    <button
                        class="zoom-button"
                        on:click={() => showFullSizeModal = true}
                        title="View full size"
                    >
                        <svg class="w-5 h-5" fill="none" stroke="currentColor" stroke-width="2" viewBox="0 0 24 24">
                            <path stroke-linecap="round" stroke-linejoin="round" d="M21 21l-6-6m2-5a7 7 0 11-14 0 7 7 0 0114 0zM10 7v3m0 0v3m0-3h3m-3 0H7"></path>
                        </svg>
                    </button>
                {:else if loadingThumbnail}
                    <div class="thumbnail-placeholder">
                        <div class="text-3xl mb-2">⏳</div>
                        <div class="text-sm">Loading preview...</div>
                    </div>
                {:else if thumbnailError}
                    <div class="thumbnail-placeholder">
                        <div class="text-3xl mb-2">❌</div>
                        <div class="text-sm">Failed to load preview</div>
                    </div>
                {:else}
                    <div class="thumbnail-placeholder">
                        <div class="text-3xl mb-2">📷</div>
                        <div class="text-sm">No preview available</div>
                        <button
                            class="load-preview-button"
                            on:click={() => {
                                loadingThumbnail = true;
                                GetImageThumbnail(image.ID)
                                    .then((thumbnail: string) => {
                                        thumbnailData = thumbnail;
                                        loadingThumbnail = false;
                                    })
                                    .catch((error: unknown) => {
                                        console.error('Failed to load thumbnail:', error);
                                        thumbnailError = true;
                                        loadingThumbnail = false;
                                    });
                            }}
                        >
                            Load Preview
                        </button>
                    </div>
                {/if}
            </div>

            <div class="info-container">
                <div class="info-section">
                    <div class="info-item">
                        <span class="info-label">Filename:</span>
                        <span class="info-value">{image.filename}</span>
                    </div>
                    <div class="info-item">
                        <span class="info-label">Path:</span>
                        <span class="info-value">{image.file_path}</span>
                    </div>
                    <div class="info-item">
                        <span class="info-label">Size:</span>
                        <span class="info-value">{formatFileSize(image.file_size)}</span>
                    </div>
                    <div class="info-item">
                        <span class="info-label">Extension:</span>
                        <span class="info-value">{image.extension}</span>
                    </div>
                    <div class="info-item">
                        <span class="info-label">Date Modified:</span>
                        <span class="info-value">{formatDate(image.modified_at)}</span>
                    </div>
                    {#if image.width && image.height}
                        <div class="info-item">
                            <span class="info-label">Dimensions:</span>
                            <span class="info-value">{image.width} × {image.height}</span>
                        </div>
                    {/if}
                </div>

                <div class="info-section">
                    <div class="info-item">
                        <span class="info-label">Status:</span>
                        <span class="info-value">{image.status}</span>
                    </div>
                    <div class="info-item">
                        <span class="info-label">Classification:</span>
                        <span class="info-value">{formatClassification(image.classification)}</span>
                    </div>
                    {#if image.hash_kind}
                        <div class="info-item">
                            <span class="info-label">Hash Kind:</span>
                            <span class="info-value">{image.hash_kind}</span>
                        </div>
                    {/if}
                    {#if image.image_hash}
                        <div class="info-item">
                            <span class="info-label">Image Hash:</span>
                            <span class="info-value hash">{image.image_hash}</span>
                        </div>
                    {/if}
                    {#if image.exif_error}
                        <div class="info-item error">
                            <span class="info-label">EXIF Error:</span>
                            <span class="info-value">{image.exif_error}</span>
                        </div>
                    {/if}
                    {#if image.decode_error}
                        <div class="info-item error">
                            <span class="info-label">Decode Error:</span>
                            <span class="info-value">{image.decode_error}</span>
                        </div>
                    {/if}
                </div>
            </div>
        </div>
    </div>
</div>

<!-- Full Size Image Modal -->
{#if showFullSizeModal}
    <div
        class="modal-overlay"
        on:click={(e) => e.target === e.currentTarget && (showFullSizeModal = false)}
        on:keydown={(e) => e.key === 'Escape' && (showFullSizeModal = false)}
        role="presentation"
    >
        <div
            class="modal-content full-size-modal"
            role="dialog"
            aria-modal="true"
            aria-labelledby="full-size-title"
            tabindex="-1"
        >
            <!-- Header -->
            <div class="modal-header">
                <h3 id="full-size-title" class="modal-title">{image.filename}</h3>
                <button
                    class="close-button"
                    on:click={() => showFullSizeModal = false}
                    aria-label="Close full size view"
                >
                    <svg class="w-6 h-6" fill="none" stroke="currentColor" stroke-width="2" viewBox="0 0 24 24">
                        <path stroke-linecap="round" stroke-linejoin="round" d="M6 18L18 6M6 6l12 12"/>
                    </svg>
                </button>
            </div>

            <!-- Image viewer -->
            <div class="fullsize-image-container">
                {#if image.thumbnail && image.thumbnail.length > 0}
                    <img src={`data:image/jpeg;base64,${btoa(String.fromCharCode(...image.thumbnail))}`} alt={image.filename} class="fullsize-image" />
                {:else if thumbnailData}
                    <img src={`data:image/jpeg;base64,${thumbnailData}`} alt={image.filename} class="fullsize-image" />
                {:else}
                    <div class="thumbnail-placeholder">
                        <div class="text-4xl mb-4">📷</div>
                        <div class="text-lg">No preview available</div>
                    </div>
                {/if}
            </div>
        </div>
    </div>
{/if}

<style>
    .modal-overlay {
        position: fixed;
        inset: 0;
        background-color: rgba(0, 0, 0, 0.6);
        backdrop-filter: blur(4px);
        display: flex;
        justify-content: center;
        align-items: center;
        z-index: 100;
        padding: 1rem;
    }

    .modal-content {
        background-color: var(--color-bg-1, #ffffff);
        border-radius: 0.75rem;
        box-shadow: 0 20px 25px -5px rgba(0, 0, 0, 0.1), 0 10px 10px -5px rgba(0, 0, 0, 0.04);
        width: 100%;
        max-width: 900px;
        max-height: calc(100vh - 2rem);
        display: flex;
        flex-direction: column;
        position: relative;
    }

    .image-details-modal {
        overflow: hidden;
    }

    .modal-header {
        display: flex;
        justify-content: space-between;
        align-items: center;
        padding: 1.5rem;
        border-bottom: 1px solid var(--color-border, #e5e7eb);
        flex-shrink: 0;
    }

    .modal-title {
        margin: 0;
        font-size: 1.5rem;
        font-weight: 600;
        color: var(--color-text, #1f2937);
    }

    .header-buttons {
        display: flex;
        gap: 0.5rem;
        align-items: center;
    }

    .flag-button-wrapper {
        background-color: rgba(0, 0, 0, 0.05);
        border-radius: 0.5rem;
        padding: 0.5rem;
        display: flex;
        align-items: center;
        justify-content: center;
        width: 3rem;
        height: 3rem;
    }

    .flag-button-wrapper :global(.flag-button) {
        width: 2rem;
        height: 2rem;
    }

    .flag-button-wrapper :global(.flag-button svg) {
        width: 100%;
        height: 100%;
    }

    :global(.dark-theme) .flag-button-wrapper {
        background-color: rgba(255, 255, 255, 0.05);
    }

    .close-button {
        background: none;
        border: none;
        cursor: pointer;
        color: #6b7280;
        padding: 0.5rem;
        border-radius: 0.375rem;
        transition: all 0.2s ease;
        display: flex;
        align-items: center;
        justify-content: center;
        width: 2.5rem;
        height: 2.5rem;
    }

    .close-button svg {
        width: 1.5rem;
        height: 1.5rem;
    }

    .close-button:hover {
        background-color: rgba(0, 0, 0, 0.05);
        color: #374151;
    }

    :global(.dark-theme) .close-button {
        color: #9ca3af;
    }

    :global(.dark-theme) .close-button:hover {
        background-color: rgba(255, 255, 255, 0.05);
        color: #d1d5db;
    }

    .modal-body {
        padding: 1.5rem;
        overflow-y: auto;
        display: grid;
        grid-template-columns: 320px 1fr;
        gap: 1.5rem;
    }

    .thumbnail-container {
        flex-shrink: 0;
        aspect-ratio: 1;
        background-color: #f3f4f6;
        border-radius: 0.5rem;
        overflow: hidden;
        position: relative;
        display: flex;
        align-items: center;
        justify-content: center;
    }

    :global(.dark-theme) .thumbnail-container {
        background-color: #374151;
    }

    .thumbnail-image {
        width: 100%;
        height: 100%;
        object-fit: contain;
    }

    .thumbnail-placeholder {
        display: flex;
        flex-direction: column;
        align-items: center;
        justify-content: center;
        color: #6b7280;
        text-align: center;
        padding: 2rem;
    }

    :global(.dark-theme) .thumbnail-placeholder {
        color: #9ca3af;
    }

    .zoom-button {
        position: absolute;
        bottom: 0.75rem;
        right: 0.75rem;
        width: 2.5rem;
        height: 2.5rem;
        background: linear-gradient(135deg, #3b82f6, #2563eb);
        color: white;
        border: none;
        border-radius: 0.5rem;
        display: flex;
        align-items: center;
        justify-content: center;
        cursor: pointer;
        transition: all 0.2s ease;
        box-shadow: 0 2px 8px rgba(0, 0, 0, 0.2);
    }

    .zoom-button:hover {
        background: linear-gradient(135deg, #2563eb, #1d4ed8);
        transform: scale(1.05);
        box-shadow: 0 4px 12px rgba(0, 0, 0, 0.3);
    }

    .load-preview-button {
        margin-top: 1rem;
        padding: 0.5rem 1rem;
        background: linear-gradient(135deg, #3b82f6, #2563eb);
        color: white;
        border: none;
        border-radius: 0.375rem;
        font-size: 0.875rem;
        cursor: pointer;
        transition: all 0.2s ease;
    }

    .load-preview-button:hover {
        background: linear-gradient(135deg, #2563eb, #1d4ed8);
    }

    .info-container {
        display: grid;
        grid-template-columns: repeat(2, 1fr);
        gap: 1.5rem;
    }

    .info-section {
        display: flex;
        flex-direction: column;
        gap: 0.75rem;
    }

    .info-item {
        display: flex;
        flex-direction: column;
        gap: 0.25rem;
    }

    .info-item.error {
        color: #dc2626;
    }

    :global(.dark-theme) .info-item.error {
        color: #ef4444;
    }

    .info-label {
        font-size: 0.75rem;
        font-weight: 600;
        text-transform: uppercase;
        letter-spacing: 0.05em;
        color: #6b7280;
    }

    :global(.dark-theme) .info-label {
        color: #9ca3af;
    }

    .info-value {
        font-size: 0.875rem;
        color: var(--color-text, #1f2937);
        word-break: break-word;
    }

    .info-value.hash {
        font-family: 'Courier New', monospace;
        font-size: 0.75rem;
    }

    :global(.dark-theme) .info-value {
        color: #e5e7eb;
    }

    /* Responsive design */
    @media (max-width: 768px) {
        .modal-body {
            grid-template-columns: 1fr;
        }

        .thumbnail-container {
            max-width: 100%;
        }

        .info-container {
            grid-template-columns: 1fr;
        }
    }

    /* Full Size Modal */
    .full-size-modal {
        max-width: 95vw;
        max-height: 95vh;
        width: auto;
        height: auto;
        overflow: hidden;
    }

    .fullsize-image-container {
        padding: 1.5rem;
        display: flex;
        align-items: center;
        justify-content: center;
        background-color: #f3f4f6;
        border-radius: 0 0 0.75rem 0.75rem;
        min-height: 400px;
        max-height: calc(95vh - 6rem);
        overflow: auto;
    }

    :global(.dark-theme) .fullsize-image-container {
        background-color: #374151;
    }

    .fullsize-image {
        max-width: 100%;
        max-height: 100%;
        object-fit: contain;
    }

    :global(.dark-theme) .modal-content {
        background-color: #1f2937;
        border-color: #374151;
    }

    :global(.dark-theme) .modal-header {
        border-bottom-color: #374151;
    }

    :global(.dark-theme) .modal-title {
        color: #f3f4f6;
    }
</style> 