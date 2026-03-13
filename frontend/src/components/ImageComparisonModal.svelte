<script lang="ts">
    import { onMount, onDestroy } from 'svelte';
    import { models } from '../../wailsjs/go/models';
    import { formatFileSize } from '../lib/utils';
    import AdvancedConfidenceDisplay from './AdvancedConfidenceDisplay.svelte';
    import FlagButton from './FlagButton.svelte';

    export let match: models.PotentialMatchDetails;
    export let onClose: () => void;
    export let onDecision: (decision: 'keep-original' | 'keep-match' | 'keep-both') => void;

    let decision: 'keep-original' | 'keep-match' | 'keep-both' | null = null;
    let showAdvancedDetails = false;
    let decisionApplied = false;
    let isProcessing = false;

    async function handleApply() {
        if (decision && !isProcessing && !decisionApplied) {
            isProcessing = true;
            decisionApplied = true;
            try {
                await onDecision(decision);
                onClose();
            } catch (error) {
                // Reset state if there was an error
                isProcessing = false;
                decisionApplied = false;
                throw error;
            }
        }
    }

    function handleKeydown(e: KeyboardEvent) {
        // Don't intercept if user is typing in an input
        if (e.target instanceof HTMLInputElement || e.target instanceof HTMLTextAreaElement) return;

        switch (e.key) {
            case 'Escape':
                onClose();
                break;
            case 'L':
            case 'l':
            case 'ArrowRight':
                decision = 'keep-original';
                break;
            case 'R':
            case 'r':
            case 'ArrowLeft':
                decision = 'keep-match';
                break;
            case 'B':
            case 'b':
                decision = 'keep-both';
                break;
            case 'Enter':
                handleApply();
                break;
        }
    }

    onMount(() => {
        window.addEventListener('keydown', handleKeydown);
    });

    onDestroy(() => {
        window.removeEventListener('keydown', handleKeydown);
    });

    // Check if an image was moved
    function isImageMoved(imageId: number): boolean {
        return decisionApplied && match.moved_image_id === imageId;
    }

    // Check if an image was selected
    function isImageSelected(imageId: number): boolean {
        return decisionApplied && match.selected_image_id === imageId;
    }
</script>

<div 
    class="modal-overlay" 
    on:click={(e) => e.target === e.currentTarget && onClose()}
    on:keydown={(e) => e.key === 'Escape' && onClose()}
    role="presentation"
>
    <div 
        class="modal-content comparison-modal" 
        role="dialog"
        aria-modal="true"
        aria-labelledby="modal-title"
        tabindex="-1"
    >
        <!-- Close button -->
        <button
            class="absolute top-4 right-4 w-10 h-10 rounded-full bg-gray-800 text-white hover:bg-gray-700 transition-colors flex items-center justify-center shadow-lg z-50"
            on:click={onClose}
            aria-label="Close modal"
        >
            <span class="text-xl font-bold">×</span>
        </button>

        <div class="flex justify-between items-center mb-6">
            <h3 id="modal-title" class="text-2xl font-semibold">Image Comparison</h3>
            <button 
                class="text-sm text-blue-600 hover:text-blue-800 underline"
                on:click={() => showAdvancedDetails = !showAdvancedDetails}
            >
                {showAdvancedDetails ? 'Hide' : 'Show'} Advanced Details
            </button>
        </div>

        <!-- Advanced Confidence Display -->
        {#if showAdvancedDetails}
            <div class="mb-6">
                <AdvancedConfidenceDisplay {match} />
            </div>
        {/if}

        <div class="grid grid-cols-2 gap-4">
            <!-- Original Image -->
            <div class="space-y-3">
                <div class="relative">
                    <h4 class="text-lg font-medium mb-2">Original Image</h4>
                    <div class="aspect-square bg-gray-200 rounded-lg overflow-hidden flex items-center justify-center relative" style="max-height: 300px;">
                        {#if match.target_base64}
                            <img
                                src={`data:image/jpeg;base64,${match.target_base64}`}
                                alt={match.target_filename}
                                class="max-h-full max-w-full object-contain"
                                style="max-height: 280px;"
                            />
                        {:else}
                            <span class="missing-preview-hint" title="File may not be accessible at the recorded path">
                                ⚠ File not accessible
                            </span>
                        {/if}

                        <!-- Selection indicator -->
                        {#if decision === 'keep-original' || decision === 'keep-both'}
                            <div class="absolute top-2 left-2 {decision === 'keep-both' ? 'bg-blue-500' : 'bg-green-500'} text-white rounded-full p-1 shadow-lg">
                                {#if decision === 'keep-both'}
                                    <svg class="w-5 h-5" fill="currentColor" viewBox="0 0 20 20">
                                        <path fill-rule="evenodd" d="M3 4a1 1 0 011-1h12a1 1 0 011 1v2a1 1 0 01-1 1H4a1 1 0 01-1-1V4zM3 10a1 1 0 011-1h6a1 1 0 011 1v6a1 1 0 01-1 1H4a1 1 0 01-1-1v-6zM14 9a1 1 0 00-1 1v6a1 1 0 001 1h2a1 1 0 001-1v-6a1 1 0 00-1-1h-2z" clip-rule="evenodd"></path>
                                    </svg>
                                {:else}
                                    <svg class="w-5 h-5" fill="currentColor" viewBox="0 0 20 20">
                                        <path fill-rule="evenodd" d="M16.707 5.293a1 1 0 010 1.414l-8 8a1 1 0 01-1.414 0l-4-4a1 1 0 011.414-1.414L8 12.586l7.293-7.293a1 1 0 011.414 0z" clip-rule="evenodd"></path>
                                    </svg>
                                {/if}
                            </div>
                        {/if}

                        <!-- Moved indicator (shows after decision is applied) -->
                        {#if isImageMoved(match.target_id)}
                            <div class="absolute top-2 left-2 bg-orange-500 text-white rounded-full p-1 shadow-lg">
                                <svg class="w-5 h-5" fill="currentColor" viewBox="0 0 20 20">
                                    <path fill-rule="evenodd" d="M3 17a1 1 0 011-1h12a1 1 0 110 2H4a1 1 0 01-1-1zM6.293 6.707a1 1 0 010-1.414l3-3a1 1 0 011.414 0l3 3a1 1 0 01-1.414 1.414L11 5.414V13a1 1 0 11-2 0V5.414L7.707 6.707a1 1 0 01-1.414 0z" clip-rule="evenodd"></path>
                                </svg>
                            </div>
                        {/if}

                        <!-- Flag Button -->
                        <div class="absolute top-2 right-2 z-10">
                            <div class="bg-gray-900 bg-opacity-80 rounded-full p-2 shadow-lg hover:bg-opacity-100 transition-all">
                                <FlagButton imageFileId={match.target_id} size="lg" />
                            </div>
                        </div>
                    </div>
                    <button
                        class="mt-3 w-full py-2 px-4 rounded-md shadow-sm font-medium transition-colors {decision === 'keep-original' ? 'bg-green-600 text-white hover:bg-green-700' : 'bg-blue-100 text-blue-800 hover:bg-blue-200'}"
                        on:click={() => decision = 'keep-original'}
                    >
                        Keep Original <span class="kbd-hint">L / →</span>
                    </button>
                </div>
                <div class="text-sm space-y-1 bg-gray-100 p-3 rounded-md">
                    <div><strong>Filename:</strong> {match.target_filename}</div>
                    <div class="truncate"><strong>Path:</strong> {match.target_filepath}</div>
                    <div><strong>Size:</strong> {formatFileSize(match.target_filesize)}</div>
                    {#if match.target_width && match.target_height}
                        <div><strong>Dimensions:</strong> {match.target_width} × {match.target_height}</div>
                    {/if}
                    {#if isImageMoved(match.target_id)}
                        <div class="text-orange-600 font-medium">✓ Moved to PhotoSquirrel-Duplicates folder</div>
                    {/if}
                </div>
            </div>

            <!-- Match Image -->
            <div class="space-y-3">
                <div class="relative">
                    <h4 class="text-lg font-medium mb-2">Matched Image</h4>
                    <div class="aspect-square bg-gray-200 rounded-lg overflow-hidden flex items-center justify-center relative" style="max-height: 300px;">
                        {#if match.match_base64}
                            <img
                                src={`data:image/jpeg;base64,${match.match_base64}`}
                                alt={match.match_filename}
                                class="max-h-full max-w-full object-contain"
                                style="max-height: 280px;"
                            />
                        {:else}
                            <span class="missing-preview-hint" title="File may not be accessible at the recorded path">
                                ⚠ File not accessible
                            </span>
                        {/if}

                        <!-- Selection indicator -->
                        {#if decision === 'keep-match' || decision === 'keep-both'}
                            <div class="absolute top-2 left-2 {decision === 'keep-both' ? 'bg-blue-500' : 'bg-green-500'} text-white rounded-full p-1 shadow-lg">
                                {#if decision === 'keep-both'}
                                    <svg class="w-5 h-5" fill="currentColor" viewBox="0 0 20 20">
                                        <path fill-rule="evenodd" d="M3 4a1 1 0 011-1h12a1 1 0 011 1v2a1 1 0 01-1 1H4a1 1 0 01-1-1V4zM3 10a1 1 0 011-1h6a1 1 0 011 1v6a1 1 0 01-1 1H4a1 1 0 01-1-1v-6zM14 9a1 1 0 00-1 1v6a1 1 0 001 1h2a1 1 0 001-1v-6a1 1 0 00-1-1h-2z" clip-rule="evenodd"></path>
                                    </svg>
                                {:else}
                                    <svg class="w-5 h-5" fill="currentColor" viewBox="0 0 20 20">
                                        <path fill-rule="evenodd" d="M16.707 5.293a1 1 0 010 1.414l-8 8a1 1 0 01-1.414 0l-4-4a1 1 0 011.414-1.414L8 12.586l7.293-7.293a1 1 0 011.414 0z" clip-rule="evenodd"></path>
                                    </svg>
                                {/if}
                            </div>
                        {/if}

                        <!-- Moved indicator (shows after decision is applied) -->
                        {#if isImageMoved(match.match_id)}
                            <div class="absolute top-2 left-2 bg-orange-500 text-white rounded-full p-1 shadow-lg">
                                <svg class="w-5 h-5" fill="currentColor" viewBox="0 0 20 20">
                                    <path fill-rule="evenodd" d="M3 17a1 1 0 011-1h12a1 1 0 110 2H4a1 1 0 01-1-1zM6.293 6.707a1 1 0 010-1.414l3-3a1 1 0 011.414 0l3 3a1 1 0 01-1.414 1.414L11 5.414V13a1 1 0 11-2 0V5.414L7.707 6.707a1 1 0 01-1.414 0z" clip-rule="evenodd"></path>
                                </svg>
                            </div>
                        {/if}

                        <!-- Flag Button -->
                        <div class="absolute top-2 right-2 z-10">
                            <div class="bg-gray-900 bg-opacity-80 rounded-full p-2 shadow-lg hover:bg-opacity-100 transition-all">
                                <FlagButton imageFileId={match.match_id} size="lg" />
                            </div>
                        </div>
                    </div>
                    <button
                        class="mt-3 w-full py-2 px-4 rounded-md shadow-sm font-medium transition-colors {decision === 'keep-match' ? 'bg-green-600 text-white hover:bg-green-700' : 'bg-blue-100 text-blue-800 hover:bg-blue-200'}"
                        on:click={() => decision = 'keep-match'}
                    >
                        Keep Match <span class="kbd-hint">R / ←</span>
                    </button>
                </div>
                <div class="text-sm space-y-1 bg-gray-100 p-3 rounded-md">
                    <div><strong>Filename:</strong> {match.match_filename}</div>
                    <div class="truncate"><strong>Path:</strong> {match.match_filepath}</div>
                    <div><strong>Size:</strong> {formatFileSize(match.match_filesize)}</div>
                    {#if match.match_width && match.match_height}
                        <div><strong>Dimensions:</strong> {match.match_width} × {match.match_height}</div>
                    {/if}
                    {#if isImageMoved(match.match_id)}
                        <div class="text-orange-600 font-medium">✓ Moved to PhotoSquirrel-Duplicates folder</div>
                    {/if}
                </div>
            </div>
        </div>

        <!-- Action Buttons -->
        <div class="mt-6 flex justify-center gap-4">
            <button
                class="py-3 px-6 rounded-md shadow-sm font-medium transition-colors {decision === 'keep-both' ? 'bg-blue-600 text-white hover:bg-blue-700' : 'bg-purple-100 text-purple-800 hover:bg-purple-200'}"
                on:click={() => decision = 'keep-both'}
            >
                Keep Both <span class="kbd-hint">B</span>
            </button>
            <button
                class="py-3 px-6 rounded-md shadow-sm font-medium transition-colors {!decision || isProcessing ? 'bg-gray-200 text-gray-500 cursor-not-allowed' : 'bg-indigo-600 text-white hover:bg-indigo-700'}"
                on:click={handleApply}
                disabled={!decision || isProcessing}
            >
                {#if isProcessing}
                    Processing...
                {:else}
                    Apply <span class="kbd-hint">Enter</span>
                {/if}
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
        background-color: rgba(0, 0, 0, 0.6);
        display: flex;
        justify-content: center;
        align-items: center;
        z-index: 10000;
        padding: 1rem;
    }

    .modal-content {
        background-color: white;
        padding: 2rem;
        border-radius: 1rem;
        box-shadow: 0 25px 50px -12px rgba(0, 0, 0, 0.25);
        width: 100%;
        position: relative;
        z-index: 10000;
        border: 1px solid #e5e7eb;
    }

    .comparison-modal {
        max-width: 90%;
        max-height: 90vh;
        overflow-y: auto;
        position: relative;
    }

    /* Ensure proper spacing and readability */
    .comparison-modal h3 {
        color: #1f2937;
        margin-bottom: 1rem;
    }

    .comparison-modal h4 {
        color: #374151;
        margin-bottom: 0.75rem;
    }

    /* File-not-accessible placeholder */
    :global(.missing-preview-hint) {
        color: #92400e;
        background-color: #fef3c7;
        border: 1px solid #f59e0b;
        padding: 0.5rem 1rem;
        border-radius: 0.375rem;
        font-size: 0.875rem;
        font-weight: 600;
        cursor: help;
    }

    /* Keyboard shortcut hints */
    :global(.kbd-hint) {
        display: inline-block;
        font-size: 0.7em;
        font-weight: 600;
        opacity: 0.6;
        margin-left: 0.3em;
        padding: 0 0.25em;
        border: 1px solid currentColor;
        border-radius: 3px;
        vertical-align: middle;
        letter-spacing: 0;
    }

    /* Scrollbar styling for better UX */
    .comparison-modal::-webkit-scrollbar {
        width: 8px;
    }

    .comparison-modal::-webkit-scrollbar-track {
        background: #f1f5f9;
        border-radius: 4px;
    }

    .comparison-modal::-webkit-scrollbar-thumb {
        background: #cbd5e1;
        border-radius: 4px;
    }

    .comparison-modal::-webkit-scrollbar-thumb:hover {
        background: #94a3b8;
    }
</style>