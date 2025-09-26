<script lang="ts">
    import QueueDashboard from '../../components/QueueDashboard.svelte';

    let showDetailedInfo = false;

    function openInfoModal() {
        showDetailedInfo = true;
    }

    function closeInfoModal() {
        showDetailedInfo = false;
    }
</script>

<div class="queue-page">
    <!-- New queue dashboard -->
    <QueueDashboard />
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
    .queue-page {
        height: 100vh;
        overflow: hidden;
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

    .modal-header {
        display: flex;
        align-items: center;
        justify-content: space-between;
        padding: 1.5rem 2rem;
        border-bottom: 1px solid #e5e7eb;
        background: linear-gradient(135deg, #f8fafc, #f1f5f9);
    }

    .modal-header h2 {
        margin: 0;
        color: #1e293b;
        font-size: 1.25rem;
        font-weight: 600;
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

    .modal-close:hover {
        background: #f1f5f9;
        color: #334155;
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

    .info-section:last-child {
        border-bottom: none;
    }

    .info-section h3 {
        margin: 0 0 1rem 0;
        color: #1e293b;
        font-size: 1.1rem;
        font-weight: 600;
    }

    .info-section p {
        margin: 0 0 1rem 0;
        color: #475569;
        line-height: 1.6;
    }

    .info-section ul {
        margin: 0;
        padding-left: 1.5rem;
        color: #475569;
    }

    .info-section li {
        margin-bottom: 0.75rem;
        line-height: 1.6;
    }

    .info-section strong {
        color: #1e293b;
        font-weight: 600;
    }

    .info-section.tip {
        background: linear-gradient(135deg, #f0f9ff, #e0f2fe);
        margin: 0;
        border-radius: 0 0 1rem 1rem;
    }

    .info-section.tip h3 {
        color: #0c4a6e;
    }
</style> 