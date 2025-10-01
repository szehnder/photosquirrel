<script lang="ts">
    export let onGetStarted: () => void;
    export let onClose: () => void;
</script>

<div
    class="modal-overlay"
    on:click={(e) => e.target === e.currentTarget && onClose()}
    on:keydown={(e) => e.key === 'Escape' && onClose()}
    role="dialog"
    aria-modal="true"
    aria-label="Welcome to Photo Squirrel"
    tabindex="0"
>
    <div
        class="modal-content"
        role="document"
        aria-labelledby="welcome-title"
    >
        <div class="welcome-header">
            <div class="squirrel-icon">🐿️</div>
            <h1 id="welcome-title" class="welcome-title">Welcome to Photo Squirrel!</h1>
            <p class="welcome-subtitle">Your intelligent image organizer</p>
        </div>

        <div class="welcome-body">
            <div class="feature-list">
                <div class="feature-item">
                    <div class="feature-icon">🔍</div>
                    <div class="feature-text">
                        <h3>Find Duplicates</h3>
                        <p>Discover duplicate images even with different names, sizes, or slight edits</p>
                    </div>
                </div>

                <div class="feature-item">
                    <div class="feature-icon">🤖</div>
                    <div class="feature-text">
                        <h3>AI Categorization</h3>
                        <p>Automatically sort images as screenshots, photos, logos, documents, and more</p>
                    </div>
                </div>

                <div class="feature-item">
                    <div class="feature-icon">📊</div>
                    <div class="feature-text">
                        <h3>Smart Analysis</h3>
                        <p>Extract detailed information including location, camera settings, and dates</p>
                    </div>
                </div>
            </div>

            <div class="getting-started">
                <h3>Ready to get started?</h3>
                <p>1. Choose a folder → 2. We analyze your images → 3. Review and organize results</p>
                <p class="time-estimate">⏱️ Most folders take just a few minutes to analyze</p>
            </div>
        </div>

        <div class="welcome-actions">
            <button
                class="modal-button secondary"
                on:click={onClose}
                aria-label="Close welcome screen"
            >
                Maybe Later
            </button>
            <button
                class="modal-button primary"
                on:click={onGetStarted}
                aria-label="Start analyzing images"
            >
                📁 Scan My Photos
            </button>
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
        background-color: rgba(0, 0, 0, 0.6);
        display: flex;
        justify-content: center;
        align-items: center;
        z-index: 10000;
        backdrop-filter: blur(4px);
    }

    .modal-content {
        background-color: var(--color-bg-1, #ffffff);
        padding: 1.5rem;
        border-radius: 1rem;
        box-shadow: 0 10px 25px rgba(0, 0, 0, 0.15);
        width: 100%;
        max-width: 550px;
        margin: 1rem;
        max-height: 85vh;
        overflow-y: auto;
    }

    .welcome-header {
        text-align: center;
        margin-bottom: 1.5rem;
    }

    .squirrel-icon {
        font-size: 3rem;
        margin-bottom: 0.75rem;
        animation: bounce 2s infinite;
    }

    @keyframes bounce {
        0%, 20%, 50%, 80%, 100% {
            transform: translateY(0);
        }
        40% {
            transform: translateY(-10px);
        }
        60% {
            transform: translateY(-5px);
        }
    }

    .welcome-title {
        font-size: 1.75rem;
        font-weight: bold;
        color: var(--color-text, #1a1a1a);
        margin: 0 0 0.25rem 0;
        background: linear-gradient(135deg, #590d82, #8a2be2);
        -webkit-background-clip: text;
        -webkit-text-fill-color: transparent;
        background-clip: text;
    }

    .welcome-subtitle {
        font-size: 1rem;
        color: var(--color-text-muted, #6b7280);
        margin: 0;
    }

    .welcome-body {
        margin-bottom: 1.5rem;
    }

    .feature-list {
        display: flex;
        flex-direction: column;
        gap: 1rem;
        margin-bottom: 1.5rem;
    }

    .feature-item {
        display: flex;
        align-items: flex-start;
        gap: 0.75rem;
        padding: 0.75rem;
        background-color: var(--color-bg-2, #f8fafc);
        border-radius: 0.5rem;
        border: 1px solid var(--color-border, #e2e8f0);
    }

    .feature-icon {
        font-size: 1.5rem;
        flex-shrink: 0;
        width: 2.5rem;
        height: 2.5rem;
        display: flex;
        align-items: center;
        justify-content: center;
        background: linear-gradient(135deg, #590d82, #8a2be2);
        border-radius: 50%;
        color: white;
    }

    .feature-text h3 {
        margin: 0 0 0.25rem 0;
        font-weight: 600;
        color: var(--color-text, #1a1a1a);
        font-size: 0.95rem;
    }

    .feature-text p {
        margin: 0;
        color: var(--color-text-muted, #6b7280);
        line-height: 1.4;
        font-size: 0.85rem;
    }

    .getting-started {
        text-align: center;
        padding: 1rem;
        background: linear-gradient(135deg, rgba(89, 13, 130, 0.1), rgba(138, 43, 226, 0.1));
        border-radius: 0.5rem;
        border: 1px solid rgba(138, 43, 226, 0.2);
    }

    .getting-started h3 {
        margin: 0 0 0.25rem 0;
        font-weight: 600;
        color: var(--color-text, #1a1a1a);
        font-size: 0.95rem;
    }

    .getting-started p {
        margin: 0;
        color: var(--color-text-muted, #6b7280);
        line-height: 1.4;
        font-size: 0.85rem;
    }

    .time-estimate {
        margin-top: 0.5rem !important;
        font-size: 0.8rem !important;
        font-style: italic;
        opacity: 0.8;
    }

    .welcome-actions {
        display: flex;
        justify-content: center;
        gap: 1rem;
        margin-top: 1.5rem;
    }

    .modal-button {
        padding: 0.6rem 1.5rem;
        border-radius: 0.5rem;
        border: none;
        cursor: pointer;
        transition: all 0.2s;
        font-weight: 600;
        font-size: 0.9rem;
        min-width: 120px;
    }

    .modal-button.secondary {
        background-color: var(--color-bg-2, #f8fafc);
        color: var(--color-text, #1a1a1a);
        border: 1px solid var(--color-border, #e2e8f0);
    }

    .modal-button.secondary:hover {
        background-color: var(--color-border, #e2e8f0);
    }

    .modal-button.primary {
        background: linear-gradient(135deg, #590d82, #8a2be2);
        color: white;
        box-shadow: 0 4px 12px rgba(138, 43, 226, 0.3);
    }

    .modal-button.primary:hover {
        transform: translateY(-1px);
        box-shadow: 0 6px 16px rgba(138, 43, 226, 0.4);
    }

    /* Dark theme support */
    :global(.dark-theme) .feature-item {
        background-color: #2d2d2d;
        border-color: #404040;
    }

    :global(.dark-theme) .getting-started {
        background: linear-gradient(135deg, rgba(89, 13, 130, 0.2), rgba(138, 43, 226, 0.2));
        border-color: rgba(138, 43, 226, 0.3);
    }

    :global(.dark-theme) .modal-button.secondary {
        background-color: #2d2d2d;
        border-color: #404040;
        color: #ffffff;
    }

    :global(.dark-theme) .modal-button.secondary:hover {
        background-color: #404040;
    }

    /* Responsive design */
    @media (max-width: 640px) {
        .modal-content {
            padding: 2rem;
            margin: 0.5rem;
        }

        .welcome-title {
            font-size: 1.75rem;
        }

        .squirrel-icon {
            font-size: 3rem;
        }

        .feature-item {
            flex-direction: column;
            text-align: center;
            gap: 0.75rem;
        }

        .feature-icon {
            align-self: center;
        }

        .welcome-actions {
            flex-direction: column;
        }

        .modal-button {
            width: 100%;
        }
    }
</style>