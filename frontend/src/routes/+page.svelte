<script lang="ts">
    import { onMount } from 'svelte';
    import { getScanPasses, getPotentialMatches } from '$lib/api';
    import type { ScanPass, PotentialMatchDetails } from '$lib/types';

    let recentScans: ScanPass[] = [];
    let selectedScan: ScanPass | null = null;
    let matches: PotentialMatchDetails[] = [];
    let loading = true;
    let error: string | null = null;

    function formatDate(dateStr: string): string {
        console.log('Formatting date:', dateStr);
        try {
            const date = new Date(dateStr);
            if (isNaN(date.getTime())) {
                console.log('Invalid date string:', dateStr);
                return 'Invalid date';
            }
            
            const formatted = `${date.toLocaleDateString()} at ${date.toLocaleTimeString()}`;
            console.log('Formatted date:', formatted);
            return formatted;
        } catch (e) {
            console.error('Error formatting date:', e);
            return 'Invalid date';
        }
    }

    onMount(async () => {
        console.log('Component mounted, loading scans...');
        try {
            console.log('Calling getScanPasses...');
            recentScans = await getScanPasses();
            console.log('Got scan passes:', recentScans);
            loading = false;
        } catch (e) {
            console.error('Error loading scans:', e);
            error = 'Failed to load recent scans: ' + (e instanceof Error ? e.message : String(e));
            loading = false;
        }
    });

    async function loadScanMatches(scanId: number) {
        console.log('Loading matches for scan:', scanId);
        try {
            matches = await getPotentialMatches(scanId);
            console.log('Got matches:', matches);
        } catch (e) {
            console.error('Error loading matches:', e);
            error = 'Failed to load scan matches: ' + (e instanceof Error ? e.message : String(e));
        }
    }

    async function handleScanSelect(scan: ScanPass) {
        if (selectedScan?.id === scan.id) {
            // Deselect if clicking the same scan
            selectedScan = null;
            matches = [];
        } else {
            // Select new scan
            selectedScan = scan;
            await loadScanMatches(scan.id);
        }
    }
</script>

<div class="flex flex-col gap-8">
    <header class="space-y-4">
        <h1 class="h1">Image Deduplication</h1>
        <p class="text-lg">Select a scan to review potential duplicates</p>
    </header>

    {#if loading}
        <div class="card p-4">
            <p>Loading scans...</p>
        </div>
    {:else if error}
        <div class="card p-4 variant-filled-error">
            <p>{error}</p>
        </div>
    {:else}
        <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-4">
            {#each recentScans as scan}
                <div 
                    class="card p-4 cursor-pointer transition-all {selectedScan?.id === scan.id ? 'variant-filled-primary' : ''}"
                    on:click={() => handleScanSelect(scan)}
                >
                    <div class="flex flex-col gap-2">
                        <h3 class="h3">{scan.target}</h3>
                        <p class="text-sm opacity-80">
                            {formatDate(scan.startTime)}
                        </p>
                        <div class="stats shadow">
                            <div class="stat">
                                <div class="stat-title">Images Found</div>
                                <div class="stat-value">{scan.imagesFound}</div>
                            </div>
                            <div class="stat">
                                <div class="stat-title">Potential Matches</div>
                                <div class="stat-value">{scan.potentialMatches}</div>
                            </div>
                        </div>
                    </div>
                </div>
            {/each}
        </div>

        {#if selectedScan && matches.length > 0}
            <div class="card p-4">
                <h2 class="h2 mb-4">Preview of Matches for {selectedScan.target}</h2>
                <div class="grid grid-cols-1 md:grid-cols-2 gap-4">
                    {#each matches.slice(0, 4) as match}
                        <div class="card p-4">
                            <div class="flex justify-between items-start mb-4">
                                <div>
                                    <h3 class="h3">{match.target_filename}</h3>
                                    <p class="text-sm opacity-80">{match.target_filepath}</p>
                                </div>
                            </div>

                            <div class="grid grid-cols-2 gap-4">
                                <div>
                                    <h4 class="h4 mb-2">Original</h4>
                                    {#if match.target_base64}
                                        <img src="data:image/*;base64,{match.target_base64}" alt={match.target_filename} class="w-full h-48 object-cover rounded" />
                                    {:else}
                                        <div class="w-full h-48 bg-surface-300 rounded flex items-center justify-center">
                                            No preview
                                        </div>
                                    {/if}
                                </div>

                                <div>
                                    <h4 class="h4 mb-2">Potential Match</h4>
                                    {#if match.match_base64}
                                        <img src="data:image/*;base64,{match.match_base64}" alt={match.match_filename} class="w-full h-48 object-cover rounded" />
                                    {:else}
                                        <div class="w-full h-48 bg-surface-300 rounded flex items-center justify-center">
                                            No preview
                                        </div>
                                    {/if}
                                </div>
                            </div>

                            <div class="mt-4 flex justify-end gap-2">
                                <a href="/scans/{selectedScan.id}" class="btn btn-sm variant-filled">
                                    Review All Matches
                                </a>
                            </div>
                        </div>
                    {/each}
                </div>
            </div>
        {:else if selectedScan}
            <div class="card p-4">
                <p>No potential matches found in this scan.</p>
            </div>
        {/if}
    {/if}
</div> 