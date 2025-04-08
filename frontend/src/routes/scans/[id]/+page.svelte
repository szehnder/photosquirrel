<script lang="ts">
    import { onMount } from 'svelte';
    import { page } from '$app/stores';
    import { getScanPassDetails, getPotentialMatches, ignorePotentialMatch, archivePotentialMatch, deleteScanPass } from '$lib/api/api';
    import type { ScanPass, PotentialMatchDetails } from '$lib/types';

    let scan: ScanPass | null = null;
    let matches: PotentialMatchDetails[] = [];
    let loading = true;
    let error: string | null = null;
    let pageNum = 1;
    const pageSize = 20;
    let hasMore = true;
    let showDeleteConfirm = false;

    async function loadScanDetails() {
        try {
            const scanId = parseInt($page.params.id);
            if (isNaN(scanId)) {
                throw new Error('Invalid scan ID');
            }
            
            scan = await getScanPassDetails(scanId);
            console.log('Scan details response:', scan);
            console.log('Scan ID from params:', scanId);
            console.log('Scan ID from response:', scan.id);
            matches = await getPotentialMatches(scanId);
            loading = false;
        } catch (e) {
            error = e instanceof Error ? e.message : 'An error occurred';
            loading = false;
        }
    }

    function handleScroll(event: Event) {
        const target = event.target as HTMLElement;
        if (target.scrollHeight - target.scrollTop <= target.clientHeight + 100) {
            loadMore();
        }
    }

    async function loadMore() {
        if (!hasMore || loading) return;
        
        loading = true;
        try {
            // TODO: Implement pagination in the API
            // For now, we'll just show all matches
            hasMore = false;
        } catch (e) {
            error = 'Failed to load more images';
        } finally {
            loading = false;
        }
    }

    async function handleIgnore(match_id: number) {
        try {
            await ignorePotentialMatch(match_id);
            matches = matches.filter(m => m.match_id !== match_id);
        } catch (e) {
            console.error('Failed to ignore match:', e);
        }
    }

    async function handleArchive(match_id: number) {
        try {
            await archivePotentialMatch(match_id);
            matches = matches.filter(m => m.match_id !== match_id);
        } catch (e) {
            console.error('Failed to archive match:', e);
        }
    }

    async function handleDelete() {
        try {
            if (!scan) return;
            console.log('Deleting scan:', scan);
            console.log('Scan ID:', scan.i_d);
            await deleteScanPass(scan.i_d);
            // Redirect to scans list
            window.location.href = '/scans';
        } catch (e) {
            console.error('Failed to delete scan:', e);
            error = e instanceof Error ? e.message : 'Failed to delete scan';
        }
    }

    onMount(() => {
        loadScanDetails();
    });
</script>

<div class="flex flex-col gap-4 h-full">
    <header class="flex justify-between items-center">
        <div class="space-y-1">
            <h1 class="h1">Scan Details</h1>
            {#if scan}
                <div class="flex items-center gap-4 text-sm">
                    <p>Target: {scan.target}</p>
                    <p class="opacity-80">Started: {new Date(scan.start_time).toLocaleString()}</p>
                </div>
            {/if}
        </div>
        {#if scan}
            <button 
                class="button button-error button-small" 
                style="color: white; background-color: #dc2626;"
                on:click={() => showDeleteConfirm = true}
            >
                Delete Scan
            </button>
        {/if}
    </header>

    {#if loading}
        <div class="flex justify-center items-center h-64">
            <span class="loading loading-spinner loading-lg"></span>
        </div>
    {:else if error}
        <div class="alert alert-error">
            <span>{error}</span>
        </div>
    {:else if scan}
        <div class="space-y-4">
            <div class="stats stats-horizontal shadow">
                <div class="stat">
                    <div class="stat-title">Images Found</div>
                    <div class="stat-value">{scan.images_found}</div>
                </div>
                <div class="stat">
                    <div class="stat-title">Potential Matches</div>
                    <div class="stat-value">{scan.potential_matches}</div>
                </div>
            </div>

            <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-4">
                {#each matches as match}
                    <div class="card bg-base-200 shadow-xl">
                        <div class="card-body">
                            <div class="flex items-center gap-2">
                                <span class="font-medium">{match.target_filename}</span>
                                <span class="text-sm opacity-80">({match.target_id}% match)</span>
                            </div>
                            <p class="text-sm opacity-80 truncate">{match.target_filepath}</p>
                            <div class="card-actions justify-end">
                                <button class="button" style="color: black; background-color: #e5e7eb;" on:click={() => handleIgnore(match.match_id)}>
                                    Ignore
                                </button>
                                <button class="button" style="color: white; background-color: #2563eb;" on:click={() => handleArchive(match.match_id)}>
                                    Archive
                                </button>
                            </div>
                        </div>
                    </div>
                {/each}
            </div>
        </div>
    {/if}
</div>

{#if showDeleteConfirm}
    <div class="modal">
        <div class="modal-content" style="background-color: white; color: black;">
            <h3>Delete Scan</h3>
            <p>Are you sure you want to delete this scan? This action cannot be undone.</p>
            <div class="button-group">
                <button class="button" style="color: black; background-color: #e5e7eb;" on:click={() => showDeleteConfirm = false}>Cancel</button>
                <button class="button button-error" style="color: white; background-color: #dc2626;" on:click={handleDelete}>Delete</button>
            </div>
        </div>
    </div>
{/if}

<style>
    .overflow-auto {
        scrollbar-width: thin;
        scrollbar-color: var(--surface-300) transparent;
    }

    .overflow-auto::-webkit-scrollbar {
        width: 8px;
    }

    .overflow-auto::-webkit-scrollbar-track {
        background: transparent;
    }

    .overflow-auto::-webkit-scrollbar-thumb {
        background-color: var(--surface-300);
        border-radius: 4px;
    }

    .stats-horizontal {
        @apply flex flex-row;
    }

    .stats-horizontal .stat {
        @apply flex-1;
    }
</style> 