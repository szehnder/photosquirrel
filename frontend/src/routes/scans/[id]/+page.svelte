<script lang="ts">
    import { onMount } from 'svelte';
    import { page } from '$app/stores';
    import type { ScanPass, PotentialMatchDetails } from '$lib/types';
    import type { PageData } from './$types';

    export let data: PageData & { params: { id: string } };
    const { id } = data.params;

    let scan: ScanPass | null = null;
    let matches: PotentialMatchDetails[] = [];
    let loading = true;
    let error: string | null = null;
    let pageNum = 1;
    const pageSize = 20;
    let hasMore = true;
    let showDeleteModal = false;

    onMount(async () => {
        try {
            scan = await window.go.main.App.GetScanPassDetails(parseInt(id));
            matches = await window.go.main.App.GetPotentialMatches(parseInt(id));
            loading = false;
        } catch (e) {
            console.error('Error loading scan details:', e);
            error = 'Failed to load scan details: ' + (e instanceof Error ? e.message : String(e));
            loading = false;
        }
    });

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

    async function handleIgnoreMatch(matchId: number) {
        try {
            await window.go.main.App.IgnorePotentialMatch(matchId);
            // Refresh matches after ignoring
            matches = await window.go.main.App.GetPotentialMatches(parseInt(id));
        } catch (e) {
            console.error('Error ignoring match:', e);
            error = 'Failed to ignore match: ' + (e instanceof Error ? e.message : String(e));
        }
    }

    async function handleArchiveMatch(matchId: number) {
        try {
            await window.go.main.App.ArchivePotentialMatch(matchId);
            // Refresh matches after archiving
            matches = await window.go.main.App.GetPotentialMatches(parseInt(id));
        } catch (e) {
            console.error('Error archiving match:', e);
            error = 'Failed to archive match: ' + (e instanceof Error ? e.message : String(e));
        }
    }

    async function handleDeleteScan() {
        try {
            await window.go.main.App.DeleteScanPass(parseInt(id));
            // Redirect to home page after successful deletion
            window.location.href = '/';
        } catch (e) {
            console.error('Error deleting scan:', e);
            error = 'Failed to delete scan: ' + (e instanceof Error ? e.message : String(e));
        }
    }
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
                on:click={() => showDeleteModal = true}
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
                                <button class="button" style="color: black; background-color: #e5e7eb;" on:click={() => handleIgnoreMatch(match.match_id)}>
                                    Ignore
                                </button>
                                <button class="button" style="color: white; background-color: #2563eb;" on:click={() => handleArchiveMatch(match.match_id)}>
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

{#if showDeleteModal}
    <div class="modal">
        <div class="modal-content" style="background-color: white; color: black;">
            <h3>Delete Scan</h3>
            <p>Are you sure you want to delete this scan? This action cannot be undone.</p>
            <div class="button-group">
                <button class="button" style="color: black; background-color: #e5e7eb;" on:click={() => showDeleteModal = false}>Cancel</button>
                <button class="button button-error" style="color: white; background-color: #dc2626;" on:click={handleDeleteScan}>Delete</button>
            </div>
        </div>
    </div>
{/if}

<style>
    /* Remove unused overflow-auto styles */
    .scrollable-content {
        scrollbar-width: thin;
        scrollbar-color: var(--surface-300) transparent;
    }

    .scrollable-content::-webkit-scrollbar {
        width: 8px;
    }

    .scrollable-content::-webkit-scrollbar-track {
        background: transparent;
    }

    .scrollable-content::-webkit-scrollbar-thumb {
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