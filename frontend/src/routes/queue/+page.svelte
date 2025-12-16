<script lang="ts">
    import QueueDashboard from '../../components/QueueDashboard.svelte';
    import QueueOverview from '../../components/QueueOverview.svelte';
    import PageSubHeader from '../../components/PageSubHeader.svelte';

    let showDetailedInfo = false;
    let currentView = 'queues'; // 'overview' | 'queues'

    // Mock data for overview since the full queue system isn't needed
    let queues: any[] = [];
    let totalTaskCounts = { pending: 0, processing: 0, completed: 0, failed: 0 };

    function openInfoModal() {
        showDetailedInfo = true;
    }

    function closeInfoModal() {
        showDetailedInfo = false;
    }
</script>

<!-- Page Sub-Header -->
<PageSubHeader
    title="Background Tasks"
    subtitle={currentView === 'overview' ? "System performance and queue metrics" : "Monitor queue status and task progress"}
>
        <div slot="controls" class="view-controls">
            <div class="view-toggle">
                <button
                    class="toggle-btn"
                    class:active={currentView === 'overview'}
                    on:click={() => currentView = 'overview'}
                >
                    📊 Overview
                </button>
                <button
                    class="toggle-btn"
                    class:active={currentView === 'queues'}
                    on:click={() => currentView = 'queues'}
                >
                    📋 Queues
                </button>
            </div>
            <button
                class="btn btn-sm variant-outline-primary info-btn"
                on:click={openInfoModal}
            >
                ❓ Help
            </button>
        </div>
    </PageSubHeader>

<div class="queue-content" class:overview-mode={currentView === 'overview'} class:queue-mode={currentView === 'queues'}>
    {#if currentView === 'overview'}
        <div class="overview-container">
            <!-- Use a separate QueueDashboard instance just for the overview -->
            <QueueDashboard showOverview={true} hideMainContent={true} />
        </div>
    {:else}
        <QueueDashboard showOverview={false} />
    {/if}
</div>

<!-- Info Modal -->
{#if showDetailedInfo}
    <div class="modal-overlay" on:click={closeInfoModal}>
        <div class="modal-content" on:click|stopPropagation>
            <div class="modal-header">
                <h2>📋 Background Tasks Explained</h2>
                <button class="modal-close" on:click={closeInfoModal}>×</button>
            </div>

            <div class="modal-body">
                <div class="info-section">
                    <h3>What are Background Tasks?</h3>
                    <p>Background tasks handle the heavy processing work that happens behind the scenes when you scan and analyze your images. These tasks run asynchronously so they don't freeze the interface.</p>
                </div>

                <div class="info-section">
                    <h3>🔄 Types of Background Tasks</h3>
                    <ul>
                        <li><strong>Image Classification:</strong> AI-powered categorization of your images (screenshot, photo, people, nature, etc.)</li>
                        <li><strong>Duplicate Detection:</strong> Finding similar images by comparing perceptual hashes</li>
                        <li><strong>Hash Generation:</strong> Creating unique fingerprints for each image to enable comparison</li>
                        <li><strong>EXIF Processing:</strong> Extracting metadata like camera settings, dates, and GPS coordinates</li>
                        <li><strong>Thumbnail Generation:</strong> Creating small preview images for faster loading</li>
                    </ul>
                </div>

                <div class="info-section">
                    <h3>📊 Queue Interface Explanation</h3>
                    <p>The interface below shows real-time information about your task queues:</p>
                    <ul>
                        <li>🔄 <strong>Pending Tasks:</strong> Work waiting to be processed (queued up)</li>
                        <li>⚡ <strong>Active Tasks:</strong> Currently running jobs being processed right now</li>
                        <li>✅ <strong>Completed Tasks:</strong> Successfully finished work</li>
                        <li>❌ <strong>Failed Tasks:</strong> Jobs that encountered errors and may need retry</li>
                        <li>📈 <strong>Statistics:</strong> Performance metrics and processing rates</li>
                    </ul>
                </div>

                <div class="info-section">
                    <h3>💡 Managing Tasks</h3>
                    <p>You can use the queue interface to:</p>
                    <ul>
                        <li><strong>Monitor Progress:</strong> See how many tasks are pending or running</li>
                        <li><strong>Retry Failed Jobs:</strong> Restart tasks that encountered errors</li>
                        <li><strong>Clear Completed Tasks:</strong> Clean up finished jobs to keep queues tidy</li>
                        <li><strong>View Details:</strong> See specific error messages or task information</li>
                        <li><strong>Pause/Resume:</strong> Control task processing if needed</li>
                    </ul>
                </div>

                <div class="info-section tip">
                    <h3>🚀 Pro Tips</h3>
                    <ul>
                        <li>Large image scans may create thousands of background tasks</li>
                        <li>Classification tasks require an AI provider (OpenAI, Google, etc.)</li>
                        <li>Failed tasks often indicate missing files or API issues</li>
                        <li>You can continue using the app while tasks run in background</li>
                    </ul>
                </div>
            </div>
        </div>
    </div>
{/if}

<style>
    .view-controls {
        display: flex;
        align-items: center;
        gap: 1rem;
    }

    .view-toggle {
        display: flex;
        background: rgba(255, 255, 255, 0.2);
        border-radius: 0.5rem;
        padding: 0.25rem;
        gap: 0.25rem;
    }

    .toggle-btn {
        padding: 0.5rem 1rem;
        border: none;
        background: transparent;
        color: rgba(255, 255, 255, 0.8);
        border-radius: 0.375rem;
        cursor: pointer;
        transition: all 0.2s ease;
        font-size: 0.875rem;
        font-weight: 500;
        white-space: nowrap;
    }

    .toggle-btn:hover {
        background: rgba(255, 255, 255, 0.1);
        color: white;
    }

    .toggle-btn.active {
        background: white;
        color: #7c3aed;
        box-shadow: 0 1px 3px rgba(0, 0, 0, 0.1);
    }

    .info-btn {
        border: 1px solid rgba(255, 255, 255, 0.3);
        color: white;
    }

    .info-btn:hover {
        background: rgba(255, 255, 255, 0.1);
        border-color: rgba(255, 255, 255, 0.5);
    }

    .queue-content {
        min-height: calc(100vh - 200px);
        overflow-y: auto;
        padding-top: 1rem;
    }

    /* Overview mode: keep margins for nice spacing */
    .queue-content.overview-mode {
        padding-top: 1.5rem;
    }

    /* Queue mode: full width with no margins */
    .queue-content.queue-mode {
        padding-top: 0;
        padding-left: 0;
        padding-right: 0;
        margin: 0 -1rem;
    }

    .overview-container {
        max-width: 1200px;
        margin: 0 auto;
        padding: 0 1rem;
        height: fit-content;
        max-height: calc(100vh - 220px); /* Ensure it fits with some padding */
        overflow-y: auto;
        background: transparent; /* Remove background to show just the cards */
    }

    /* Modal Styles for info modal (keep existing modal) */
    .modal-overlay {
        position: fixed;
        top: 0;
        left: 0;
        right: 0;
        bottom: 0;
        background: rgba(0, 0, 0, 0.6);
        display: flex;
        align-items: center;
        justify-content: center;
        z-index: 1000;
        padding: 2rem;
    }

    .modal-content {
        background: white;
        border-radius: 1rem;
        max-width: 650px;
        width: 100%;
        max-height: 80vh;
        overflow: hidden;
        box-shadow: 0 25px 50px -12px rgba(0, 0, 0, 0.25);
        display: flex;
        flex-direction: column;
    }

    :global(.dark-theme) .modal-content {
        background: #1f2937;
        box-shadow: 0 25px 50px -12px rgba(0, 0, 0, 0.5);
    }

    .modal-header {
        display: flex;
        align-items: center;
        justify-content: space-between;
        padding: 1.5rem 2rem;
        border-bottom: 1px solid #e5e7eb;
        background: linear-gradient(135deg, #f8fafc, #f1f5f9);
    }

    :global(.dark-theme) .modal-header {
        background: linear-gradient(135deg, #374151, #1f2937);
        border-bottom: 1px solid #374151;
    }

    .modal-header h2 {
        margin: 0;
        color: #1e293b;
        font-size: 1.25rem;
        font-weight: 600;
    }

    :global(.dark-theme) .modal-header h2 {
        color: #f9fafb;
    }

    .modal-close {
        background: none;
        border: none;
        font-size: 1.5rem;
        color: #64748b;
        cursor: pointer;
        width: 32px;
        height: 32px;
        display: flex;
        align-items: center;
        justify-content: center;
        border-radius: 0.5rem;
        transition: all 0.15s ease;
    }

    :global(.dark-theme) .modal-close {
        color: #9ca3af;
    }

    .modal-close:hover {
        background: #f1f5f9;
        color: #334155;
    }

    :global(.dark-theme) .modal-close:hover {
        background: #374151;
        color: #e5e7eb;
    }

    .modal-body {
        padding: 0;
        overflow-y: auto;
        flex: 1;
    }

    .info-section {
        padding: 1.5rem 2rem;
        border-bottom: 1px solid #f1f5f9;
    }

    :global(.dark-theme) .info-section {
        border-bottom: 1px solid #374151;
    }

    .info-section:last-child {
        border-bottom: none;
    }

    .info-section h3 {
        margin: 0 0 1rem 0;
        color: #1e293b;
        font-size: 1.1rem;
        font-weight: 600;
    }

    :global(.dark-theme) .info-section h3 {
        color: #f9fafb;
    }

    .info-section p {
        margin: 0 0 1rem 0;
        color: #475569;
        line-height: 1.6;
    }

    :global(.dark-theme) .info-section p {
        color: #d1d5db;
    }

    .info-section ul {
        margin: 0;
        padding-left: 1.5rem;
        color: #475569;
    }

    :global(.dark-theme) .info-section ul {
        color: #d1d5db;
    }

    .info-section li {
        margin-bottom: 0.75rem;
        line-height: 1.6;
    }

    .info-section strong {
        color: #1e293b;
        font-weight: 600;
    }

    :global(.dark-theme) .info-section strong {
        color: #f9fafb;
    }

    .info-section.tip {
        background: linear-gradient(135deg, #f0f9ff, #e0f2fe);
        margin: 0;
        border-radius: 0 0 1rem 1rem;
    }

    :global(.dark-theme) .info-section.tip {
        background: linear-gradient(135deg, #1e3a5f, #1e293b);
    }

    .info-section.tip h3 {
        color: #0c4a6e;
    }

    :global(.dark-theme) .info-section.tip h3 {
        color: #93c5fd;
    }
</style> 