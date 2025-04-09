<script lang="ts">
    import { onMount } from 'svelte';
    import { app } from '../../../wailsjs/go/models';
    import { GetConfig } from '../../../wailsjs/go/app/App.js';
    
    let config: app.ConfigResponse | null = null;
    let error: string | null = null;

    onMount(() => {
        GetConfig().then((response: app.ConfigResponse) => {
            config = response;
        }).catch((e: unknown) => {
            error = e instanceof Error ? e.message : 'Failed to load configuration';
        });
    });
</script>

<div class="about-container">
    <h1>About</h1>
    
    {#if error}
        <div class="error-message">
            {error}
        </div>
    {:else if config}
        <div class="config-section">
            <h2>Application Settings</h2>
            <div class="config-grid">
                <div class="config-item">
                    <span class="label">Concurrent Workers</span>
                    <span class="value">{config.concurrent_workers}</span>
                </div>
                <div class="config-item">
                    <span class="label">Distance Threshold</span>
                    <span class="value">{config.distance_threshold}</span>
                </div>
                <div class="config-item">
                    <span class="label">Size Threshold</span>
                    <span class="value">{config.size_threshold.toLocaleString()} bytes</span>
                </div>
            </div>
        </div>

        <div class="config-section">
            <h2>Database Configuration</h2>
            <div class="config-grid">
                <div class="config-item">
                    <span class="label">Host</span>
                    <span class="value">{config.psql.host}</span>
                </div>
                <div class="config-item">
                    <span class="label">Port</span>
                    <span class="value">{config.psql.port}</span>
                </div>
                <div class="config-item">
                    <span class="label">Database</span>
                    <span class="value">{config.psql.database}</span>
                </div>
                <div class="config-item">
                    <span class="label">Options</span>
                    <span class="value">{config.psql.options}</span>
                </div>
            </div>
        </div>

        <div class="config-section">
            <h2>Redis Configuration</h2>
            <div class="config-grid">
                <div class="config-item">
                    <span class="label">Host</span>
                    <span class="value">{config.redis.host}</span>
                </div>
                <div class="config-item">
                    <span class="label">Port</span>
                    <span class="value">{config.redis.port}</span>
                </div>
            </div>
        </div>
    {:else}
        <div class="loading">Loading configuration...</div>
    {/if}
</div>

<style>
    .about-container {
        max-width: 800px;
        margin: 0 auto;
        padding: 2rem;
    }

    h1 {
        font-size: 2rem;
        margin-bottom: 2rem;
        color: var(--color-text-1);
    }

    h2 {
        font-size: 1.5rem;
        margin: 1.5rem 0 1rem;
        color: var(--color-text-2);
    }

    .config-section {
        background-color: var(--color-bg-2);
        border-radius: 0.5rem;
        padding: 1.5rem;
        margin-bottom: 2rem;
        box-shadow: 0 2px 4px rgba(0, 0, 0, 0.1);
    }

    .config-grid {
        display: grid;
        grid-template-columns: repeat(auto-fit, minmax(250px, 1fr));
        gap: 1rem;
    }

    .config-item {
        display: flex;
        flex-direction: column;
        gap: 0.25rem;
    }

    .label {
        font-size: 0.875rem;
        color: var(--color-text-3);
    }

    .value {
        font-size: 1rem;
        color: var(--color-text-1);
        font-weight: 500;
    }

    .loading {
        text-align: center;
        padding: 2rem;
        color: var(--color-text-2);
    }

    .error-message {
        background-color: var(--color-error-bg);
        color: var(--color-error-text);
        padding: 1rem;
        border-radius: 0.5rem;
        margin-bottom: 1rem;
    }
</style> 