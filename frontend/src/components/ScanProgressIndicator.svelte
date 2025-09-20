<script lang="ts">
    import { onMount, onDestroy } from 'svelte';
    import { models } from '../../wailsjs/go/models';

    export let activeScan: models.ScanPass | null = null;
    export let onShowConsole: (scanId: number) => void;

    let progress = 0;
    let currentStep = '';
    let isProcessing = false;
    let scanDetails = {
        filesFound: 0,
        imagesProcessed: 0,
        totalImages: 0,
        elapsedTime: '00:00:00'
    };

    let startTime: Date | null = null;
    let intervalId: number | null = null;

    onMount(() => {
        if (activeScan) {
            startTracking();
        }
    });

    onDestroy(() => {
        if (intervalId) {
            clearInterval(intervalId);
        }
    });

    function startTracking() {
        if (!activeScan) return;

        isProcessing = true;
        startTime = new Date(activeScan.start_time);
        currentStep = 'Scanning directory...';

        // Start polling for updates every second
        intervalId = setInterval(updateProgress, 1000);
    }

    function updateProgress() {
        if (!activeScan || !startTime) return;

        // Calculate elapsed time
        const now = new Date();
        const elapsed = now.getTime() - startTime.getTime();
        scanDetails.elapsedTime = formatDuration(elapsed);

        // Simulate progress based on scan data (you'd replace this with real WebSocket data)
        if (activeScan.files_found > 0) {
            scanDetails.filesFound = activeScan.files_found;
            scanDetails.totalImages = activeScan.images_found;
            currentStep = `Processing ${scanDetails.totalImages} images...`;

            // Mock progress calculation (replace with real data)
            progress = Math.min((scanDetails.imagesProcessed / scanDetails.totalImages) * 100, 90);
        }

        // Check if scan is completed
        if (activeScan.finished_time && activeScan.finished_time > 0) {
            progress = 100;
            currentStep = 'Scan completed!';
            isProcessing = false;
            if (intervalId) {
                clearInterval(intervalId);
                intervalId = null;
            }
        }
    }

    function formatDuration(ms: number): string {
        const seconds = Math.floor(ms / 1000);
        const minutes = Math.floor(seconds / 60);
        const hours = Math.floor(minutes / 60);

        return `${hours.toString().padStart(2, '0')}:${(minutes % 60).toString().padStart(2, '0')}:${(seconds % 60).toString().padStart(2, '0')}`;
    }

    function handleShowConsole() {
        if (activeScan) {
            onShowConsole(activeScan.id);
        }
    }

    $: if (activeScan) {
        startTracking();
    }
</script>

{#if activeScan && isProcessing}
    <div class="progress-container">
        <div class="progress-header">
            <div class="progress-info">
                <h3 class="progress-title">
                    <span class="scan-icon">🔍</span>
                    Scanning: {activeScan.target}
                </h3>
                <p class="progress-step">{currentStep}</p>
            </div>
            <button
                class="console-button"
                on:click={handleShowConsole}
                title="View scan console output"
                aria-label="View detailed console output for this scan"
            >
                <span class="console-icon">ℹ️</span>
            </button>
        </div>

        <div class="progress-bar-container">
            <div class="progress-bar">
                <div
                    class="progress-fill"
                    style="width: {progress}%"
                    class:pulsing={isProcessing && progress < 100}
                ></div>
            </div>
            <span class="progress-percentage">{Math.round(progress)}%</span>
        </div>

        <div class="progress-stats">
            <div class="stat-item">
                <span class="stat-label">Files found:</span>
                <span class="stat-value">{scanDetails.filesFound.toLocaleString()}</span>
            </div>
            <div class="stat-item">
                <span class="stat-label">Images:</span>
                <span class="stat-value">{scanDetails.totalImages.toLocaleString()}</span>
            </div>
            <div class="stat-item">
                <span class="stat-label">Elapsed:</span>
                <span class="stat-value">{scanDetails.elapsedTime}</span>
            </div>
        </div>
    </div>
{/if}

<style>
    .progress-container {
        background: linear-gradient(135deg, #590d82, #8a2be2);
        color: white;
        padding: 1rem;
        border-radius: 0.75rem;
        margin: 1rem 0;
        box-shadow: 0 4px 12px rgba(138, 43, 226, 0.3);
        border: 1px solid rgba(255, 255, 255, 0.1);
        backdrop-filter: blur(10px);
    }

    .progress-header {
        display: flex;
        justify-content: space-between;
        align-items: flex-start;
        margin-bottom: 1rem;
    }

    .progress-info {
        flex: 1;
    }

    .progress-title {
        margin: 0 0 0.25rem 0;
        font-size: 1rem;
        font-weight: 600;
        display: flex;
        align-items: center;
        gap: 0.5rem;
    }

    .scan-icon {
        font-size: 1.2rem;
        animation: pulse 2s infinite;
    }

    @keyframes pulse {
        0%, 100% { opacity: 1; }
        50% { opacity: 0.6; }
    }

    .progress-step {
        margin: 0;
        font-size: 0.85rem;
        opacity: 0.9;
        font-style: italic;
    }

    .console-button {
        background: rgba(255, 255, 255, 0.1);
        border: 1px solid rgba(255, 255, 255, 0.2);
        color: white;
        border-radius: 0.5rem;
        padding: 0.5rem;
        cursor: pointer;
        transition: all 0.2s;
        display: flex;
        align-items: center;
        justify-content: center;
        width: 2.5rem;
        height: 2.5rem;
    }

    .console-button:hover {
        background: rgba(255, 255, 255, 0.2);
        transform: translateY(-1px);
    }

    .console-icon {
        font-size: 1.1rem;
    }

    .progress-bar-container {
        display: flex;
        align-items: center;
        gap: 0.75rem;
        margin-bottom: 1rem;
    }

    .progress-bar {
        flex: 1;
        height: 0.75rem;
        background: rgba(255, 255, 255, 0.2);
        border-radius: 0.375rem;
        overflow: hidden;
        box-shadow: inset 0 2px 4px rgba(0, 0, 0, 0.1);
    }

    .progress-fill {
        height: 100%;
        background: linear-gradient(90deg, #ffffff, #f0f0f0);
        border-radius: 0.375rem;
        transition: width 0.3s ease;
        position: relative;
    }

    .progress-fill.pulsing::after {
        content: '';
        position: absolute;
        top: 0;
        left: 0;
        right: 0;
        bottom: 0;
        background: linear-gradient(90deg, transparent, rgba(255, 255, 255, 0.3), transparent);
        animation: shimmer 2s infinite;
    }

    @keyframes shimmer {
        0% { transform: translateX(-100%); }
        100% { transform: translateX(100%); }
    }

    .progress-percentage {
        font-weight: 600;
        font-size: 0.9rem;
        min-width: 3rem;
        text-align: right;
    }

    .progress-stats {
        display: flex;
        gap: 1.5rem;
        font-size: 0.8rem;
    }

    .stat-item {
        display: flex;
        flex-direction: column;
        gap: 0.1rem;
    }

    .stat-label {
        opacity: 0.8;
        font-size: 0.75rem;
    }

    .stat-value {
        font-weight: 600;
        font-size: 0.85rem;
    }

    /* Dark theme support */
    :global(.dark-theme) .progress-container {
        border-color: rgba(255, 255, 255, 0.05);
    }

    /* Responsive design */
    @media (max-width: 640px) {
        .progress-container {
            padding: 0.75rem;
        }

        .progress-title {
            font-size: 0.9rem;
        }

        .progress-stats {
            gap: 1rem;
            font-size: 0.75rem;
        }

        .console-button {
            width: 2rem;
            height: 2rem;
            padding: 0.25rem;
        }
    }
</style>