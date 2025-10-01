<script lang="ts">
    export let isOpen = false;
    export let queueName = '';
    export let description = '';

    function closeModal() {
        isOpen = false;
    }

    function handleBackdropClick(e: MouseEvent) {
        if (e.target === e.currentTarget) {
            closeModal();
        }
    }
</script>

{#if isOpen}
    <div class="modal-overlay" on:click={handleBackdropClick}>
        <div class="modal-container">
            <div class="modal-header">
                <h2>{queueName}</h2>
                <button class="close-btn" on:click={closeModal}>
                    <svg class="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                        <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M6 18L18 6M6 6l12 12" />
                    </svg>
                </button>
            </div>
            <div class="modal-body">
                <p class="description">{description}</p>
            </div>
            <div class="modal-footer">
                <button class="btn-primary" on:click={closeModal}>Got it</button>
            </div>
        </div>
    </div>
{/if}

<style>
    .modal-overlay {
        position: fixed;
        top: 0;
        left: 0;
        right: 0;
        bottom: 0;
        background-color: rgba(0, 0, 0, 0.6);
        backdrop-filter: blur(4px);
        display: flex;
        align-items: center;
        justify-content: center;
        z-index: 10000;
        padding: 1rem;
    }

    .modal-container {
        background: white;
        border-radius: 0.75rem;
        box-shadow: 0 20px 25px -5px rgba(0, 0, 0, 0.1), 0 10px 10px -5px rgba(0, 0, 0, 0.04);
        max-width: 500px;
        width: 100%;
        overflow: hidden;
    }

    .modal-header {
        display: flex;
        justify-content: space-between;
        align-items: center;
        padding: 1.5rem;
        background: linear-gradient(135deg, #9333ea, #7e22ce);
        color: white;
    }

    .modal-header h2 {
        font-size: 1.25rem;
        font-weight: 600;
        margin: 0;
    }

    .close-btn {
        background: none;
        border: none;
        color: white;
        cursor: pointer;
        padding: 0.25rem;
        display: flex;
        align-items: center;
        justify-content: center;
        border-radius: 0.25rem;
        transition: background-color 0.15s;
    }

    .close-btn:hover {
        background-color: rgba(255, 255, 255, 0.1);
    }

    .modal-body {
        padding: 1.5rem;
    }

    .description {
        color: #374151;
        line-height: 1.6;
        margin: 0;
    }

    .modal-footer {
        padding: 1rem 1.5rem;
        background-color: #f9fafb;
        display: flex;
        justify-content: flex-end;
    }

    .btn-primary {
        background: linear-gradient(135deg, #9333ea, #7e22ce);
        color: white;
        padding: 0.5rem 1.5rem;
        border: none;
        border-radius: 0.5rem;
        font-weight: 500;
        cursor: pointer;
        transition: all 0.15s;
    }

    .btn-primary:hover {
        transform: translateY(-1px);
        box-shadow: 0 4px 6px -1px rgba(147, 51, 234, 0.3);
    }

    /* Dark theme */
    :global(.dark-theme) .modal-container {
        background: #1f2937;
    }

    :global(.dark-theme) .description {
        color: #e5e7eb;
    }

    :global(.dark-theme) .modal-footer {
        background-color: #111827;
    }
</style>
