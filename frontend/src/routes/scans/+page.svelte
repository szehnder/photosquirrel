<script lang="ts">
    import { onMount } from 'svelte';
    import { getScanPasses } from '$lib/api/api';
    import type { ScanPass } from '$lib/types';

    let scans: ScanPass[] = [];
    let loading = true;
    let error: string | null = null;

    async function loadScans() {
        try {
            scans = await getScanPasses();
            loading = false;
        } catch (e) {
            error = e instanceof Error ? e.message : 'An error occurred';
            loading = false;
        }
    }

    onMount(() => {
        loadScans();
    });
</script>

<div class="scans-list">
    <h1>Scan History</h1>
    {#if loading}
        <div class="flex justify-center items-center h-64">
            <span class="loading loading-spinner loading-lg"></span>
        </div>
    {:else if error}
        <div class="alert alert-error">
            <span>{error}</span>
        </div>
    {:else if scans.length === 0}
        <div class="alert alert-info">
            <span>No scan passes found. Start a new scan to begin.</span>
        </div>
    {:else}
        <div class="scans-grid">
            {#each scans as scan}
                <a href="/scans/{scan.i_d}" class="scan-card">
                    <h3>Scan #{scan.i_d}</h3>
                    <p>Target: {scan.target}</p>
                    <p>Started: {new Date(scan.start_time).toLocaleString()}</p>
                    <p>Images Found: {scan.images_found}</p>
                    <p>Potential Matches: {scan.potential_matches}</p>
                </a>
            {/each}
        </div>
    {/if}
</div>

<style>
    .scans-list {
        padding: 2rem;
    }

    .scans-grid {
        display: grid;
        grid-template-columns: repeat(auto-fill, minmax(300px, 1fr));
        gap: 1rem;
        margin-top: 2rem;
    }

    .scan-card {
        background-color: var(--color-bg-2);
        padding: 1.5rem;
        border-radius: 0.5rem;
        text-decoration: none;
        color: inherit;
        transition: transform 0.2s;
    }

    .scan-card:hover {
        transform: translateY(-2px);
    }

    .scan-card h3 {
        margin: 0 0 1rem 0;
    }

    .scan-card p {
        margin: 0.5rem 0;
    }
</style> 