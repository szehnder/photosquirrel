<script lang="ts">
    import { onMount } from 'svelte';
    import { app } from '../../../wailsjs/go/models';
    import { GetConfig, CheckServiceStatus, OpenAsyncMon } from '../../../wailsjs/go/app/App.js';
    
    let config: app.ConfigResponse | null = null;
    let error: string | null = null;
    let serviceStatus: Record<string, boolean> = {};
    let loadingStatus = true;

    onMount(() => {
        GetConfig().then((response: app.ConfigResponse) => {
            config = response;
        }).catch((e: unknown) => {
            error = e instanceof Error ? e.message : 'Failed to load configuration';
        });

        // Check service status
        CheckServiceStatus().then((status: Record<string, boolean>) => {
            serviceStatus = status;
            loadingStatus = false;
        }).catch((e: unknown) => {
            console.error('Failed to check service status:', e);
            loadingStatus = false;
        });
    });

    function openAsyncMon() {
        OpenAsyncMon().catch((e: unknown) => {
            console.error('Failed to open asyncmon:', e);
        });
    }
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

        <div class="config-section">
            <h2>Service Status</h2>
            {#if loadingStatus}
                <div class="loading">Checking service status...</div>
            {:else}
                <div class="service-status">
                    <div class="status-item">
                        <span class="label">Database</span>
                        <span class="status {serviceStatus.database ? 'online' : 'offline'}">
                            {serviceStatus.database ? '🟢 Online' : '🔴 Offline'}
                        </span>
                    </div>
                    <div class="status-item">
                        <span class="label">Redis</span>
                        <span class="status {serviceStatus.redis ? 'online' : 'offline'}">
                            {serviceStatus.redis ? '🟢 Online' : '🔴 Offline'}
                        </span>
                    </div>
                </div>
                
                {#if !serviceStatus.database || !serviceStatus.redis}
                    <div class="docker-instructions">
                        <h3>Services Not Running</h3>
                        <p>It looks like the required services (database and/or Redis) are not running. To start them with Docker Compose:</p>
                        <div class="code-block">
                            <code>docker-compose up -d</code>
                        </div>
                        <p>This will start:</p>
                        <ul>
                            <li>PostgreSQL database</li>
                            <li>Redis server</li>
                            <li>AsyncMon web interface</li>
                            <li>Worker services</li>
                        </ul>
                        <p>After starting the services, refresh this page to check the status again.</p>
                    </div>
                {/if}
            {/if}
        </div>

        <div class="config-section">
            <h2>AsyncMon Queue Monitor</h2>
            <p>Monitor your background job queues and task processing in real-time.</p>
            <button class="asyncmon-button" on:click={openAsyncMon}>
                🚀 Open AsyncMon
            </button>
            <p class="asyncmon-hint">Opens the AsyncMon web interface in your default browser</p>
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

    .service-status {
        display: flex;
        flex-direction: column;
        gap: 0.75rem;
    }

    .status-item {
        display: flex;
        justify-content: space-between;
        align-items: center;
        padding: 0.5rem;
        background-color: var(--color-bg-3);
        border-radius: 0.25rem;
    }

    .status {
        font-weight: 600;
        font-size: 0.875rem;
    }

    .status.online {
        color: #10b981;
    }

    .status.offline {
        color: #ef4444;
    }

    .docker-instructions {
        margin-top: 1rem;
        padding: 1rem;
        background-color: var(--color-bg-3);
        border-radius: 0.5rem;
        border-left: 4px solid #f59e0b;
    }

    .docker-instructions h3 {
        margin: 0 0 0.5rem 0;
        color: var(--color-text-1);
        font-size: 1.125rem;
    }

    .docker-instructions p {
        margin: 0.5rem 0;
        color: var(--color-text-2);
    }

    .docker-instructions ul {
        margin: 0.5rem 0;
        padding-left: 1.5rem;
        color: var(--color-text-2);
    }

    .docker-instructions li {
        margin: 0.25rem 0;
    }

    .code-block {
        background-color: var(--color-bg-1);
        padding: 0.75rem;
        border-radius: 0.25rem;
        margin: 0.5rem 0;
        font-family: 'Courier New', monospace;
        font-size: 0.875rem;
    }

    .code-block code {
        color: var(--color-text-1);
    }

    .asyncmon-button {
        background-color: #3b82f6;
        color: white;
        border: none;
        padding: 0.75rem 1.5rem;
        border-radius: 0.5rem;
        font-size: 1rem;
        font-weight: 600;
        cursor: pointer;
        transition: background-color 0.2s;
        margin: 0.5rem 0;
    }

    .asyncmon-button:hover {
        background-color: #2563eb;
    }

    .asyncmon-button:active {
        background-color: #1d4ed8;
    }

    .asyncmon-hint {
        font-size: 0.875rem;
        color: var(--color-text-3);
        margin-top: 0.5rem;
    }
</style> 