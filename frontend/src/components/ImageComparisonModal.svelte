<script lang="ts">
    import { models } from '../../wailsjs/go/models';
    import { formatFileSize } from '../lib/utils';

    export let match: models.PotentialMatchDetails;
    export let onClose: () => void;
    export let onDecision: (decision: 'keep-original' | 'keep-match' | 'keep-both') => void;

    let decision: 'keep-original' | 'keep-match' | 'keep-both' | null = null;

    function handleApply() {
        if (decision) {
            onDecision(decision);
            onClose();
        }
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
            class="absolute top-2 right-2 w-11 h-11 rounded-full bg-surface-900 text-surface-50 hover:bg-surface-800 transition-colors flex items-center justify-center shadow-lg z-[10001]"
            on:click={onClose}
            aria-label="Close modal"
        >
            <span class="text-2xl font-bold">×</span>
        </button>

        <div class="flex justify-between items-center mb-6">
            <h3 id="modal-title" class="text-2xl font-semibold">Image Comparison</h3>
        </div>

        <div class="grid grid-cols-2 gap-4">
            <!-- Original Image -->
            <div class="space-y-3">
                <div class="relative">
                    <h4 class="text-lg font-medium mb-2">Original Image</h4>
                    <div class="aspect-square bg-surface-200 rounded-lg overflow-hidden flex items-center justify-center" style="max-height: 300px;">
                        {#if match.target_base64}
                            <img 
                                src={`data:image/jpeg;base64,${match.target_base64}`}
                                alt={match.target_filename} 
                                class="max-h-full max-w-full object-contain"
                                style="max-height: 280px;"
                            />
                        {:else}
                            <span class="text-surface-500">No preview</span>
                        {/if}
                    </div>
                    <button 
                        class="btn mt-3 w-full py-2 rounded-md shadow-sm font-medium transition-colors {decision === 'keep-original' ? 'bg-emerald-500 text-white' : 'bg-blue-100 text-blue-800 hover:bg-blue-200'}"
                        on:click={() => decision = 'keep-original'}
                    >
                        Keep Original
                    </button>
                </div>
                <div class="text-sm space-y-1 bg-surface-200 p-3 rounded">
                    <div><strong>Filename:</strong> {match.target_filename}</div>
                    <div class="truncate"><strong>Path:</strong> {match.target_filepath}</div>
                    <div><strong>Size:</strong> {formatFileSize(match.target_filesize)}</div>
                </div>
            </div>

            <!-- Match Image -->
            <div class="space-y-3">
                <div class="relative">
                    <h4 class="text-lg font-medium mb-2">Matched Image</h4>
                    <div class="aspect-square bg-surface-200 rounded-lg overflow-hidden flex items-center justify-center" style="max-height: 300px;">
                        {#if match.match_base64}
                            <img 
                                src={`data:image/jpeg;base64,${match.match_base64}`}
                                alt={match.match_filename} 
                                class="max-h-full max-w-full object-contain"
                                style="max-height: 280px;"
                            />
                        {:else}
                            <span class="text-surface-500">No preview</span>
                        {/if}
                    </div>
                    <button 
                        class="btn mt-3 w-full py-2 rounded-md shadow-sm font-medium transition-colors {decision === 'keep-match' ? 'bg-emerald-500 text-white' : 'bg-blue-100 text-blue-800 hover:bg-blue-200'}"
                        on:click={() => decision = 'keep-match'}
                    >
                        Keep Match
                    </button>
                </div>
                <div class="text-sm space-y-1 bg-surface-200 p-3 rounded">
                    <div><strong>Filename:</strong> {match.match_filename}</div>
                    <div class="truncate"><strong>Path:</strong> {match.match_filepath}</div>
                    <div><strong>Size:</strong> {formatFileSize(match.match_filesize)}</div>
                </div>
            </div>
        </div>

        <!-- Action Buttons -->
        <div class="mt-4 flex justify-center gap-3">
            <button 
                class="btn py-2 px-4 rounded-md shadow-sm font-medium transition-colors {decision === 'keep-both' ? 'bg-emerald-500 text-white' : 'bg-purple-100 text-purple-800 hover:bg-purple-200'}"
                on:click={() => decision = 'keep-both'}
            >
                Keep Both Images
            </button>
            <button 
                class="btn py-2 px-4 rounded-md shadow-sm font-medium transition-colors {!decision ? 'bg-gray-100 text-gray-400 cursor-not-allowed' : 'bg-indigo-500 text-white hover:bg-indigo-600'}"
                on:click={handleApply}
                disabled={!decision}
            >
                Apply Decision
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
        z-index: 9999; /* Much higher z-index to appear above header */
    }

    .modal-content {
        background-color: var(--color-bg-1, #ffffff);
        padding: 1.5rem;
        border-radius: 0.5rem;
        box-shadow: 0 2px 10px rgba(0, 0, 0, 0.1);
        width: 100%;
        position: relative;
        z-index: 10000; /* Even higher z-index than the overlay to ensure it's on top */
    }
    
    .comparison-modal {
        max-width: 80%;
        max-height: 85vh;
        overflow-y: auto;
        margin: 20px;
        position: relative;
    }
</style>