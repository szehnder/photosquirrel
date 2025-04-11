<script lang="ts">
    import { models } from '../../wailsjs/go/models';
    import { formatFileSize } from '../lib/utils';

    export let match: models.PotentialMatchDetails;
    export let onClose: () => void;
</script>

<div class="fixed inset-0 z-50">
    <!-- Backdrop -->
    <button 
        class="absolute inset-0 bg-black/50 backdrop-blur-sm w-full h-full"
        on:click={onClose}
        on:keydown={(e) => e.key === 'Escape' && onClose()}
        aria-label="Close match comparison"
    ></button>
    
    <!-- Modal -->
    <div class="absolute top-1/2 left-1/2 -translate-x-1/2 -translate-y-1/2 w-full max-w-6xl">
        <div class="bg-surface-100 rounded-lg shadow-xl p-6 mx-4">
            <div class="flex justify-between items-center mb-4">
                <h3 class="text-lg font-semibold">Image Comparison</h3>
                <button 
                    class="btn btn-sm variant-filled"
                    on:click={onClose}
                >
                    Close
                </button>
            </div>
            <div class="grid grid-cols-2 gap-4">
                <div>
                    <h4 class="text-sm font-medium mb-2">Original</h4>
                    {#if match.target_base64}
                        <img 
                            src={`data:image/jpeg;base64,${match.target_base64}`}
                            alt={match.target_filename} 
                            class="w-full rounded"
                        />
                    {:else}
                        <div class="w-full aspect-square bg-surface-300 rounded flex items-center justify-center">
                            No preview
                        </div>
                    {/if}
                    <div class="mt-2 text-sm">
                        <div><strong>Filename:</strong> {match.target_filename}</div>
                        <div><strong>Path:</strong> {match.target_filepath}</div>
                        <div><strong>Size:</strong> {formatFileSize(match.target_filesize)}</div>
                    </div>
                </div>
                <div>
                    <h4 class="text-sm font-medium mb-2">Match</h4>
                    {#if match.match_base64}
                        <img 
                            src={`data:image/jpeg;base64,${match.match_base64}`}
                            alt={match.match_filename} 
                            class="w-full rounded"
                        />
                    {:else}
                        <div class="w-full aspect-square bg-surface-300 rounded flex items-center justify-center">
                            No preview
                        </div>
                    {/if}
                    <div class="mt-2 text-sm">
                        <div><strong>Filename:</strong> {match.match_filename}</div>
                        <div><strong>Path:</strong> {match.match_filepath}</div>
                        <div><strong>Size:</strong> {formatFileSize(match.match_filesize)}</div>
                    </div>
                </div>
            </div>
        </div>
    </div>
</div> 