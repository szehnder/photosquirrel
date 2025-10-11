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
        <!-- Close button -->
        <button
            class="absolute top-2 right-2 w-11 h-11 rounded-full bg-surface-900 text-surface-50 hover:bg-surface-800 transition-colors flex items-center justify-center shadow-lg z-[10001]"
            on:click={onClose}
            aria-label="Close modal"
        >
            <span class="text-2xl font-bold">×</span>
        </button>

        <!-- Flag button -->
        <div class="absolute top-2 right-16 z-[10001]">
            <div class="bg-surface-900 rounded-full p-2 shadow-lg">
                <FlagButton imageFileId={image.ID} size="lg" />
            </div>
        </div>

        <div class="mb-6">
            <h3 id="modal-title" class="text-2xl font-semibold">Image Details</h3>
        </div>

        <div class="flex flex-col md:flex-row gap-6">
            <div class="flex-shrink-0 flex items-center justify-center bg-surface-200 rounded-lg overflow-hidden relative" style="min-width: 200px; min-height: 200px; max-width: 320px; max-height: 320px;">
                {#if image.thumbnail && image.thumbnail.length > 0}
                    <img src={`data:image/jpeg;base64,${btoa(String.fromCharCode(...image.thumbnail))}`} alt={image.filename} class="max-h-80 max-w-80 object-contain" />
                    <button
                        class="absolute bottom-2 right-2 w-10 h-10 bg-blue-600 hover:bg-blue-700 text-white rounded-lg flex items-center justify-center transition-all duration-200 hover:scale-105 shadow-lg"
                        on:click={() => showFullSizeModal = true}
                        title="View full size"
                    >
                        <svg class="w-5 h-5" fill="none" stroke="currentColor" stroke-width="2" viewBox="0 0 24 24">
                            <path stroke-linecap="round" stroke-linejoin="round" d="M21 21l-6-6m2-5a7 7 0 11-14 0 7 7 0 0114 0zM10 7v3m0 0v3m0-3h3m-3 0H7"></path>
                        </svg>
                    </button>
                {:else if thumbnailData}
                    <img src={`data:image/jpeg;base64,${thumbnailData}`} alt={image.filename} class="max-h-80 max-w-80 object-contain" />
                    <button
                        class="absolute bottom-2 right-2 w-10 h-10 bg-blue-600 hover:bg-blue-700 text-white rounded-lg flex items-center justify-center transition-all duration-200 hover:scale-105 shadow-lg"
                        on:click={() => showFullSizeModal = true}
                        title="View full size"
                    >
                        <svg class="w-5 h-5" fill="none" stroke="currentColor" stroke-width="2" viewBox="0 0 24 24">
                            <path stroke-linecap="round" stroke-linejoin="round" d="M21 21l-6-6m2-5a7 7 0 11-14 0 7 7 0 0114 0zM10 7v3m0 0v3m0-3h3m-3 0H7"></path>
                        </svg>
                    </button>
                {:else if loadingThumbnail}
                    <div class="text-surface-500 text-center p-4">
                        <div class="text-lg mb-2">⏳</div>
                        <div class="text-sm">Loading preview...</div>
                    </div>
                {:else if thumbnailError}
                    <div class="text-surface-500 text-center p-4">
                        <div class="text-lg mb-2">❌</div>
                        <div class="text-sm">Failed to load preview</div>
                    </div>
                {:else}
                    <div class="text-surface-500 text-center p-4">
                        <div class="text-lg mb-2">📷</div>
                        <div class="text-sm">No preview available</div>
                        <div class="text-xs mt-1">Click to load preview</div>
                        <button 
                            class="mt-2 px-3 py-1 bg-blue-500 text-white text-xs rounded hover:bg-blue-600"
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
            <div class="flex-1 bg-surface-100 p-4 rounded-lg">
                <div class="grid grid-cols-1 md:grid-cols-2 gap-4 text-sm">
                    <div class="space-y-2">
                        <div class="break-words"><strong>Filename:</strong> {image.filename}</div>
                        <div class="break-words"><strong>Path:</strong> {image.file_path}</div>
                        <div><strong>Size:</strong> {formatFileSize(image.file_size)}</div>
                        <div><strong>Extension:</strong> {image.extension}</div>
                        <div><strong>Date Modified:</strong> {formatDate(image.modified_at)}</div>
                        {#if image.width && image.height}
                            <div><strong>Dimensions:</strong> {image.width} × {image.height}</div>
                        {/if}
                    </div>
                    <div class="space-y-2">
                        <div><strong>Status:</strong> {image.status}</div>
                        <div><strong>Classification:</strong> {formatClassification(image.classification)}</div>
                        {#if image.hash_kind}
                            <div><strong>Hash Kind:</strong> {image.hash_kind}</div>
                        {/if}
                        {#if image.image_hash}
                            <div><strong>Image Hash:</strong> {image.image_hash}</div>
                        {/if}
                        {#if image.exif_error}
                            <div class="text-red-600"><strong>EXIF Error:</strong> {image.exif_error}</div>
                        {/if}
                        {#if image.decode_error}
                            <div class="text-red-600"><strong>Decode Error:</strong> {image.decode_error}</div>
                        {/if}
                    </div>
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
            <!-- Close button -->
            <button 
                class="absolute top-4 right-4 w-10 h-10 bg-black bg-opacity-50 hover:bg-opacity-70 text-white rounded-full flex items-center justify-center transition-all duration-200 hover:scale-110 z-[10001]"
                on:click={() => showFullSizeModal = false}
                aria-label="Close full size view"
            >
                <span class="text-xl font-bold">×</span>
            </button>

            <div class="mb-4">
                <h3 id="full-size-title" class="text-xl font-semibold">{image.filename}</h3>
            </div>

            <div class="flex items-center justify-center bg-surface-200 rounded-lg overflow-auto" style="max-height: 80vh;">
                {#if image.thumbnail && image.thumbnail.length > 0}
                    <img src={`data:image/jpeg;base64,${btoa(String.fromCharCode(...image.thumbnail))}`} alt={image.filename} class="max-w-full max-h-full object-contain" />
                {:else if thumbnailData}
                    <img src={`data:image/jpeg;base64,${thumbnailData}`} alt={image.filename} class="max-w-full max-h-full object-contain" />
                {:else}
                    <div class="text-surface-500 text-center p-8">
                        <div class="text-2xl mb-4">📷</div>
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
        background-color: var(--color-bg-1, #ffffff);
        padding: 1.5rem;
        border-radius: 0.5rem;
        box-shadow: 0 2px 10px rgba(0, 0, 0, 0.1);
        width: 100%;
        position: relative;
        z-index: 10000;
    }
    .image-details-modal {
        max-width: 900px;
        width: 90vw;
        max-height: 85vh;
        overflow-y: auto;
        margin: 20px;
        position: relative;
    }

    .full-size-modal {
        max-width: 95vw;
        max-height: 95vh;
        width: auto;
        height: auto;
        margin: 20px;
        position: relative;
        background-color: var(--color-bg-1, #ffffff);
        padding: 1.5rem;
        border-radius: 0.5rem;
        box-shadow: 0 4px 20px rgba(0, 0, 0, 0.3);
    }
</style> 