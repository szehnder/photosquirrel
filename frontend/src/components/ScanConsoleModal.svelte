<script lang="ts">
    import { onMount, onDestroy } from 'svelte';
    import { models } from '../../wailsjs/go/models';

    export let scanPass: models.ScanPass | null = null;
    export let onClose: () => void;

    let consoleOutput: string[] = [];
    let consoleContainer: HTMLDivElement;
    let autoScroll = true;
    let intervalId: number | null = null;

    onMount(() => {
        if (scanPass) {
            startMonitoring();
        }
        // Focus the modal for keyboard navigation
        document.addEventListener('keydown', handleKeydown);
    });

    onDestroy(() => {
        if (intervalId) {
            clearInterval(intervalId);
        }
        document.removeEventListener('keydown', handleKeydown);
    });

    function handleKeydown(event: KeyboardEvent) {
        if (event.key === 'Escape') {
            onClose();
        }
    }

    function startMonitoring() {
        if (!scanPass) return;

        // Initialize with scan details
        addLogEntry(`[${formatTime(new Date())}] Starting scan: ${scanPass.target}`);
        addLogEntry(`[${formatTime(new Date())}] Size threshold: ${scanPass.size_threshold} bytes`);
        addLogEntry(`[${formatTime(new Date())}] Distance threshold: ${scanPass.distance_threshold}`);
        addLogEntry(`[${formatTime(new Date())}] Concurrent workers: ${scanPass.concurrent_workers}`);
        addLogEntry(`[${formatTime(new Date())}] ─────────────────────────────────────────`);

        // Simulate real-time updates (replace with actual WebSocket/polling)
        intervalId = setInterval(updateConsole, 1000);
    }

    function updateConsole() {
        if (!scanPass) return;

        // Mock console output - replace with real data from backend
        const mockUpdates = [
            'Scanning directory structure...',
            `Found ${scanPass.files_found} files total`,
            `Identified ${scanPass.images_found} image files`,
            'Starting hash generation...',
            'Processing images with perceptual hashing...',
            'Extracting EXIF metadata...',
            'Storing results in database...',
        ];

        if (consoleOutput.length < mockUpdates.length + 4) {
            const nextUpdate = mockUpdates[consoleOutput.length - 4];
            if (nextUpdate) {
                addLogEntry(`[${formatTime(new Date())}] ${nextUpdate}`);
            }
        }

        // Check if scan is completed
        if (scanPass.finished_time && scanPass.finished_time > 0) {
            if (!consoleOutput.some(line => line.includes('Scan completed'))) {
                addLogEntry(`[${formatTime(new Date(scanPass.finished_time))}] Scan completed successfully!`);
                addLogEntry(`[${formatTime(new Date(scanPass.finished_time))}] Total duration: ${formatDuration(scanPass.duration || 0)}`);
                if (intervalId) {
                    clearInterval(intervalId);
                    intervalId = null;
                }
            }
        }
    }

    function addLogEntry(message: string) {
        consoleOutput = [...consoleOutput, message];

        // Auto-scroll to bottom if enabled
        if (autoScroll && consoleContainer) {
            setTimeout(() => {
                consoleContainer.scrollTop = consoleContainer.scrollHeight;
            }, 10);
        }
    }

    function formatTime(date: Date): string {
        return date.toTimeString().split(' ')[0];
    }

    function formatDuration(seconds: number): string {
        const hours = Math.floor(seconds / 3600);
        const minutes = Math.floor((seconds % 3600) / 60);
        const secs = Math.floor(seconds % 60);

        if (hours > 0) {
            return `${hours}h ${minutes}m ${secs}s`;
        } else if (minutes > 0) {
            return `${minutes}m ${secs}s`;
        } else {
            return `${secs}s`;
        }
    }

    function toggleAutoScroll() {
        autoScroll = !autoScroll;
        if (autoScroll && consoleContainer) {
            consoleContainer.scrollTop = consoleContainer.scrollHeight;
        }
    }

    function clearConsole() {
        consoleOutput = [];
    }

    function exportLogs() {
        const logText = consoleOutput.join('\n');
        const blob = new Blob([logText], { type: 'text/plain' });
        const url = URL.createObjectURL(blob);
        const a = document.createElement('a');
        a.href = url;
        a.download = `scan-${scanPass?.id}-${new Date().toISOString().split('T')[0]}.log`;
        document.body.appendChild(a);
        a.click();
        document.body.removeChild(a);
        URL.revokeObjectURL(url);
    }

    $: if (scanPass && !intervalId) {
        startMonitoring();
    }
</script>

<div
    class="modal-overlay"
    on:click={(e) => e.target === e.currentTarget && onClose()}
    role="dialog"
    aria-modal="true"
    aria-label="Scan Console Output"
    tabindex="0"
>
    <div
        class="modal-content"
        role="document"
        aria-labelledby="console-title"
    >
        <div class="console-header">
            <div class="header-info">
                <h2 id="console-title" class="console-title">
                    <span class="console-icon">💻</span>
                    Scan Console
                </h2>
                {#if scanPass}
                    <p class="scan-info">
                        <span class="scan-path">{scanPass.target}</span>
                        <span class="scan-id">ID: {scanPass.id}</span>
                    </p>
                {/if}
            </div>

            <div class="header-controls">
                <button
                    class="control-button"
                    class:active={autoScroll}
                    on:click={toggleAutoScroll}
                    title="Toggle auto-scroll"
                    aria-label={autoScroll ? 'Disable auto-scroll' : 'Enable auto-scroll'}
                >
                    <span class="control-icon">{autoScroll ? '⏸️' : '▶️'}</span>
                    Auto-scroll
                </button>

                <button
                    class="control-button"
                    on:click={clearConsole}
                    title="Clear console output"
                    aria-label="Clear console output"
                >
                    <span class="control-icon">🗑️</span>
                    Clear
                </button>

                <button
                    class="control-button"
                    on:click={exportLogs}
                    title="Export logs to file"
                    aria-label="Export logs to file"
                >
                    <span class="control-icon">💾</span>
                    Export
                </button>

                <button
                    class="close-button"
                    on:click={onClose}
                    title="Close console"
                    aria-label="Close console modal"
                >
                    <span class="close-icon">✕</span>
                </button>
            </div>
        </div>

        <div
            class="console-output"
            bind:this={consoleContainer}
            role="log"
            aria-live="polite"
            aria-label="Console output"
        >
            {#each consoleOutput as line, index}
                <div class="console-line" class:highlight={line.includes('completed') || line.includes('Error')}>
                    <span class="line-number">{(index + 1).toString().padStart(3, '0')}</span>
                    <span class="line-content">{line}</span>
                </div>
            {/each}

            {#if consoleOutput.length === 0}
                <div class="empty-state">
                    <span class="empty-icon">📋</span>
                    <p>No console output yet...</p>
                </div>
            {/if}
        </div>

        <div class="console-footer">
            <div class="footer-stats">
                <span class="stat">Lines: {consoleOutput.length}</span>
                <span class="stat">
                    Status: {scanPass?.finished_time ? 'Completed' : 'Running'}
                </span>
            </div>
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
        background-color: rgba(0, 0, 0, 0.7);
        display: flex;
        justify-content: center;
        align-items: center;
        z-index: 1000;
        backdrop-filter: blur(4px);
    }

    .modal-content {
        background-color: var(--color-bg-1, #ffffff);
        border-radius: 0.75rem;
        box-shadow: 0 10px 25px rgba(0, 0, 0, 0.2);
        width: 90vw;
        height: 80vh;
        max-width: 1000px;
        display: flex;
        flex-direction: column;
        overflow: hidden;
    }

    .console-header {
        padding: 1rem 1.5rem;
        border-bottom: 1px solid var(--color-border, #e2e8f0);
        background: linear-gradient(135deg, #590d82, #8a2be2);
        color: white;
        display: flex;
        justify-content: space-between;
        align-items: flex-start;
    }

    .header-info {
        flex: 1;
    }

    .console-title {
        margin: 0 0 0.5rem 0;
        font-size: 1.25rem;
        font-weight: 600;
        display: flex;
        align-items: center;
        gap: 0.5rem;
    }

    .console-icon {
        font-size: 1.5rem;
    }

    .scan-info {
        margin: 0;
        font-size: 0.85rem;
        opacity: 0.9;
        display: flex;
        flex-direction: column;
        gap: 0.25rem;
    }

    .scan-path {
        font-family: 'Monaco', 'Menlo', 'Consolas', monospace;
        background: rgba(255, 255, 255, 0.1);
        padding: 0.25rem 0.5rem;
        border-radius: 0.25rem;
    }

    .scan-id {
        font-size: 0.75rem;
        opacity: 0.7;
    }

    .header-controls {
        display: flex;
        gap: 0.5rem;
        align-items: center;
    }

    .control-button {
        background: rgba(255, 255, 255, 0.1);
        border: 1px solid rgba(255, 255, 255, 0.2);
        color: white;
        border-radius: 0.375rem;
        padding: 0.375rem 0.75rem;
        cursor: pointer;
        transition: all 0.2s;
        font-size: 0.75rem;
        display: flex;
        align-items: center;
        gap: 0.25rem;
    }

    .control-button:hover {
        background: rgba(255, 255, 255, 0.2);
    }

    .control-button.active {
        background: rgba(255, 255, 255, 0.25);
        border-color: rgba(255, 255, 255, 0.4);
    }

    .control-icon {
        font-size: 0.875rem;
    }

    .close-button {
        background: rgba(255, 255, 255, 0.1);
        border: 1px solid rgba(255, 255, 255, 0.2);
        color: white;
        border-radius: 0.375rem;
        padding: 0.5rem;
        cursor: pointer;
        transition: all 0.2s;
        display: flex;
        align-items: center;
        justify-content: center;
        width: 2rem;
        height: 2rem;
    }

    .close-button:hover {
        background: rgba(255, 0, 0, 0.2);
    }

    .close-icon {
        font-size: 1rem;
        font-weight: bold;
    }

    .console-output {
        flex: 1;
        padding: 1rem;
        background: #1a1a1a;
        color: #f0f0f0;
        font-family: 'Monaco', 'Menlo', 'Consolas', monospace;
        font-size: 0.875rem;
        line-height: 1.5;
        overflow-y: auto;
        white-space: pre-wrap;
    }

    .console-line {
        display: flex;
        margin-bottom: 0.125rem;
        padding: 0.125rem 0;
    }

    .console-line.highlight {
        background: rgba(138, 43, 226, 0.1);
        border-left: 3px solid #8a2be2;
        padding-left: 0.5rem;
    }

    .line-number {
        color: #666;
        margin-right: 1rem;
        user-select: none;
        flex-shrink: 0;
    }

    .line-content {
        flex: 1;
    }

    .empty-state {
        display: flex;
        flex-direction: column;
        align-items: center;
        justify-content: center;
        height: 100%;
        color: #666;
    }

    .empty-icon {
        font-size: 3rem;
        margin-bottom: 1rem;
    }

    .console-footer {
        padding: 0.75rem 1.5rem;
        border-top: 1px solid var(--color-border, #e2e8f0);
        background-color: var(--color-bg-2, #f8fafc);
    }

    .footer-stats {
        display: flex;
        gap: 2rem;
        font-size: 0.75rem;
        color: var(--color-text-muted, #6b7280);
    }

    .stat {
        font-family: 'Monaco', 'Menlo', 'Consolas', monospace;
    }

    /* Dark theme support */
    :global(.dark-theme) .console-footer {
        background-color: #2d2d2d;
        border-color: #404040;
    }

    :global(.dark-theme) .console-output {
        background: #0a0a0a;
        color: #e0e0e0;
    }

    /* Responsive design */
    @media (max-width: 768px) {
        .modal-content {
            width: 95vw;
            height: 90vh;
        }

        .console-header {
            padding: 0.75rem 1rem;
            flex-direction: column;
            gap: 1rem;
        }

        .header-controls {
            width: 100%;
            justify-content: space-between;
        }

        .control-button {
            font-size: 0.7rem;
            padding: 0.25rem 0.5rem;
        }
    }
</style>