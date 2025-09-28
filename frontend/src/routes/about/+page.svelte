<script lang="ts">
    import { onMount } from 'svelte';
    import { app } from '../../../wailsjs/go/models';
    import { GetConfig, CheckServiceStatus, OpenAsyncMon } from '../../../wailsjs/go/app/App.js';
    import PageSubHeader from '../../components/PageSubHeader.svelte';
    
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

<PageSubHeader
    title="About"
    subtitle="Application configuration and system information"
/>

<div class="about-container">
    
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
            <h2>Data Storage</h2>
            <div class="config-grid">
                <div class="config-item">
                    <span class="label">Database Type</span>
                    <span class="value">SQLite (Embedded)</span>
                </div>
                <div class="config-item">
                    <span class="label">Data Directory</span>
                    <span class="value">./data/</span>
                </div>
                <div class="config-item">
                    <span class="label">Queue Storage</span>
                    <span class="value">./data/queues.db</span>
                </div>
                <div class="config-item">
                    <span class="label">Backup Location</span>
                    <span class="value">./data/backups/</span>
                </div>
            </div>
        </div>

        <div class="config-section">
            <h2>Application Information</h2>
            <div class="config-grid">
                <div class="config-item">
                    <span class="label">Application Mode</span>
                    <span class="value">Embedded/Desktop</span>
                </div>
                <div class="config-item">
                    <span class="label">Configuration Files</span>
                    <span class="value">Stored locally with application data</span>
                </div>
                <div class="config-item">
                    <span class="label">Hash Algorithm</span>
                    <span class="value">{config.hash_algorithm || 'average'}</span>
                </div>
                <div class="config-item">
                    <span class="label">Queue System</span>
                    <span class="value">Embedded BBolt Database</span>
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
                        <span class="label">SQLite Database</span>
                        <span class="status {serviceStatus.database ? 'online' : 'offline'}">
                            {serviceStatus.database ? '🟢 Online' : '🔴 Offline'}
                        </span>
                    </div>
                    <div class="status-item">
                        <span class="label">Queue System</span>
                        <span class="status {serviceStatus.queue ? 'online' : 'offline'}">
                            {serviceStatus.queue ? '🟢 Online' : '🔴 Offline'}
                        </span>
                    </div>
                    <div class="status-item">
                        <span class="label">WebSocket Server</span>
                        <span class="status {serviceStatus.websocket ? 'online' : 'offline'}">
                            {serviceStatus.websocket ? '🟢 Online' : '🔴 Offline'}
                        </span>
                    </div>
                    {#if config.classification_provider}
                    <div class="status-item">
                        <span class="label">AI Classification ({config.classification_provider})</span>
                        <span class="status {serviceStatus.classification ? 'online' : 'offline'}">
                            {serviceStatus.classification ? '🟢 Configured' : '🟡 Not Configured'}
                        </span>
                    </div>
                    {/if}
                </div>
                
                {#if !serviceStatus.database}
                    <div class="docker-instructions">
                        <h3>Database Not Available</h3>
                        <p>The SQLite database appears to be offline. This could indicate:</p>
                        <ul>
                            <li>Database file permissions issue</li>
                            <li>Data directory not writable</li>
                            <li>Database corruption (check logs)</li>
                        </ul>
                        <p>Try restarting the application or check the application logs for errors.</p>
                    </div>
                {/if}
            {/if}
        </div>

        <div class="config-section">
            <h2>Data Management</h2>
            <p>Your scan data, duplicate detection results, and image classifications are stored locally in the application's data directory.</p>
            <div class="data-info">
                <div class="info-item">
                    <strong>Images:</strong> Your original image files are never modified or moved by this application.
                </div>
                <div class="info-item">
                    <strong>Data Storage:</strong> Only metadata and scan results are stored in the local database.
                </div>
                <div class="info-item">
                    <strong>Backups:</strong> Automatic backups are created before database migrations.
                </div>
                <div class="info-item">
                    <strong>Reset:</strong> Use the Settings page to reset all stored data if needed.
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

    .data-info {
        display: flex;
        flex-direction: column;
        gap: 0.75rem;
        margin-top: 1rem;
    }

    .info-item {
        padding: 0.75rem;
        background-color: var(--color-bg-3);
        border-radius: 0.375rem;
        border-left: 3px solid #10b981;
        color: var(--color-text-2);
        line-height: 1.5;
    }

    .info-item strong {
        color: var(--color-text-1);
    }
</style> 