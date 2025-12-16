<script lang="ts">
    import { onMount } from 'svelte';
    import { models } from '@wailsjs/go/models';
    import { GetScanPasses } from '@wailsjs/go/app/App';
    import ScanTimingDisplay from '../../components/ScanTimingDisplay.svelte';

    let recentScans: models.ScanPass[] = [];
    let selectedScanId: number | null = null;
    let showDetailed = false;
    let loading = false;
    let error: string | null = null;

    onMount(async () => {
        await loadRecentScans();
    });

    async function loadRecentScans() {
        loading = true;
        error = null;
        
        try {
            recentScans = await GetScanPasses();
            if (recentScans.length > 0) {
                selectedScanId = recentScans[0].id;
            }
        } catch (err) {
            error = err instanceof Error ? err.message : 'Failed to load recent scans';
        } finally {
            loading = false;
        }
    }

    function formatDate(dateString: string): string {
        return new Date(dateString).toLocaleString();
    }

    function formatDuration(nanoseconds: number): string {
        const duration = nanoseconds / 1e9; // Convert to seconds
        if (duration < 1) {
            return `${(duration * 1000).toFixed(0)}ms`;
        } else if (duration < 60) {
            return `${duration.toFixed(1)}s`;
        } else {
            const minutes = Math.floor(duration / 60);
            const seconds = duration % 60;
            return `${minutes}m ${seconds.toFixed(0)}s`;
        }
    }
</script>

<svelte:head>
    <title>Performance Analytics - Photo Squirrel</title>
</svelte:head>

<div class="container mx-auto p-4 space-y-6">
    <div class="flex items-center justify-between">
        <h1 class="text-3xl font-bold">📊 Performance Analytics</h1>
        <div class="flex items-center gap-4">
            <label class="flex items-center gap-2 cursor-pointer">
                <input 
                    type="checkbox" 
                    bind:checked={showDetailed}
                    class="checkbox"
                />
                <span>Show Detailed Metrics</span>
            </label>
        </div>
    </div>

    {#if loading}
        <div class="card p-4">
            <div class="flex items-center gap-2">
                <div class="loading loading-spinner loading-sm"></div>
                <span>Loading performance data...</span>
            </div>
        </div>
    {:else if error}
        <div class="card p-4 variant-filled-error">
            <p>{error}</p>
        </div>
    {:else}
        <!-- Scan Selection -->
        <div class="card p-4">
            <h2 class="text-xl font-semibold mb-4">Select Scan for Analysis</h2>
            
            {#if recentScans.length > 0}
                <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-4">
                    {#each recentScans as scan}
                        <div 
                            class="card p-4 cursor-pointer transition-colors {selectedScanId === scan.id ? 'variant-filled-primary' : 'variant-soft-surface hover:variant-soft-primary'}"
                            on:click={() => selectedScanId = scan.id}
                        >
                            <div class="flex items-center justify-between mb-2">
                                <h3 class="font-semibold">Scan #{scan.id}</h3>
                                <span class="text-sm text-surface-600">{formatDate(scan.start_time)}</span>
                            </div>
                            
                            <div class="space-y-1 text-sm">
                                <div class="flex justify-between">
                                    <span>Target:</span>
                                    <span class="truncate max-w-xs" title={scan.target}>
                                        {scan.target.split('/').pop()}
                                    </span>
                                </div>
                                <div class="flex justify-between">
                                    <span>Images:</span>
                                    <span class="font-mono">{scan.images_found}</span>
                                </div>
                                <div class="flex justify-between">
                                    <span>Duration:</span>
                                    <span class="font-mono">{formatDuration(scan.duration)}</span>
                                </div>
                                <div class="flex justify-between">
                                    <span>Duplicates:</span>
                                    <span class="font-mono">{scan.potential_matches}</span>
                                </div>
                                <div class="flex justify-between">
                                    <span>Workers:</span>
                                    <span class="font-mono">{scan.concurrent_workers}</span>
                                </div>
                            </div>
                        </div>
                    {/each}
                </div>
            {:else}
                <div class="text-center py-8">
                    <p class="text-surface-600">No scans found. Run a scan to see performance metrics.</p>
                </div>
            {/if}
        </div>

        <!-- Performance Display -->
        {#if selectedScanId}
            <ScanTimingDisplay scanTiming={{ id: selectedScanId }} />
        {/if}
    {/if}
</div> 