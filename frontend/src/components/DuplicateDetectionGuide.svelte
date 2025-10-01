<script lang="ts">
    export let isOpen = false;

    function close() {
        isOpen = false;
    }

    function handleBackdropClick(event: MouseEvent) {
        if (event.target === event.currentTarget) {
            close();
        }
    }
</script>

{#if isOpen}
    <div
        class="modal-overlay"
        on:click={handleBackdropClick}
        on:keydown={(e) => e.key === 'Escape' && close()}
        role="dialog"
        aria-modal="true"
        aria-labelledby="guide-title"
        tabindex="0"
    >
        <div class="modal-content" role="document">
            <div class="modal-header">
                <h2 id="guide-title">🔍 How We Find Duplicates</h2>
                <button
                    class="close-btn"
                    on:click={close}
                    aria-label="Close guide"
                >
                    <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
                        <line x1="18" y1="6" x2="6" y2="18"/>
                        <line x1="6" y1="6" x2="18" y2="18"/>
                    </svg>
                </button>
            </div>

            <div class="guide-content">
                <div class="intro-section">
                    <p>Photo Squirrel uses advanced visual comparison to find images that look similar, even if they have different:</p>
                    <ul class="feature-list">
                        <li>📁 File names</li>
                        <li>📏 Sizes or resolutions</li>
                        <li>🎨 Formats (JPG vs PNG)</li>
                        <li>✂️ Slight edits or crops</li>
                    </ul>
                </div>

                <div class="process-section">
                    <h3>📋 The Process</h3>
                    <div class="process-steps">
                        <div class="step">
                            <div class="step-number">1</div>
                            <div class="step-content">
                                <h4>Visual Fingerprinting</h4>
                                <p>Each image gets a unique "fingerprint" based on its visual content</p>
                            </div>
                        </div>
                        <div class="step">
                            <div class="step-number">2</div>
                            <div class="step-content">
                                <h4>Smart Comparison</h4>
                                <p>We compare these fingerprints to find similar images</p>
                            </div>
                        </div>
                        <div class="step">
                            <div class="step-number">3</div>
                            <div class="step-content">
                                <h4>Confidence Scoring</h4>
                                <p>You see how confident we are that images are duplicates</p>
                            </div>
                        </div>
                        <div class="step">
                            <div class="step-number">4</div>
                            <div class="step-content">
                                <h4>Your Choice</h4>
                                <p>You decide what to keep, move, or delete</p>
                            </div>
                        </div>
                    </div>
                </div>

                <div class="benefits-section">
                    <h3>✨ Why This Matters</h3>
                    <div class="benefits-grid">
                        <div class="benefit">
                            <div class="benefit-icon">💾</div>
                            <div class="benefit-text">
                                <h4>Save Storage Space</h4>
                                <p>Remove duplicate photos cluttering your drives</p>
                            </div>
                        </div>
                        <div class="benefit">
                            <div class="benefit-icon">📂</div>
                            <div class="benefit-text">
                                <h4>Organize Better</h4>
                                <p>Keep the best version of each photo</p>
                            </div>
                        </div>
                        <div class="benefit">
                            <div class="benefit-icon">🔎</div>
                            <div class="benefit-text">
                                <h4>Find Hidden Duplicates</h4>
                                <p>Discover forgotten copies across different folders</p>
                            </div>
                        </div>
                    </div>
                </div>

                <div class="tips-section">
                    <h3>💡 Pro Tips</h3>
                    <div class="tips-list">
                        <div class="tip">
                            <strong>Similarity Sensitivity:</strong> Use "Strict" for exact matches, "Relaxed" to catch more variations
                        </div>
                        <div class="tip">
                            <strong>File Size Filter:</strong> Set a minimum size to skip thumbnails and tiny images
                        </div>
                        <div class="tip">
                            <strong>Review Results:</strong> Always check before deleting - you have the final say
                        </div>
                    </div>
                </div>
            </div>

            <div class="modal-footer">
                <button class="btn btn-primary" on:click={close}>
                    Got it!
                </button>
            </div>
        </div>
    </div>
{/if}

<style>
    .modal-overlay {
        position: fixed;
        inset: 0;
        background: rgba(0, 0, 0, 0.5);
        display: flex;
        align-items: center;
        justify-content: center;
        z-index: 10000 !important;
        padding: 1rem;
    }

    .modal-content {
        background: white;
        border-radius: 12px;
        box-shadow: 0 20px 25px -5px rgba(0, 0, 0, 0.1), 0 10px 10px -5px rgba(0, 0, 0, 0.04);
        max-width: 600px;
        width: 100%;
        max-height: 90vh;
        overflow: hidden;
        display: flex;
        flex-direction: column;
    }

    .modal-header {
        display: flex;
        justify-content: space-between;
        align-items: center;
        padding: 1.5rem;
        border-bottom: 1px solid #e5e7eb;
    }

    .modal-header h2 {
        margin: 0;
        font-size: 1.5rem;
        font-weight: 600;
        color: #111827;
    }

    .close-btn {
        background: none;
        border: none;
        cursor: pointer;
        padding: 0.5rem;
        border-radius: 6px;
        transition: background-color 0.2s ease;
    }

    .close-btn:hover {
        background-color: #f3f4f6;
    }

    .close-btn svg {
        width: 20px;
        height: 20px;
        color: #6b7280;
    }

    .guide-content {
        padding: 1.5rem;
        overflow-y: auto;
        flex: 1;
    }

    .intro-section {
        margin-bottom: 2rem;
    }

    .intro-section p {
        margin-bottom: 1rem;
        color: #4b5563;
        line-height: 1.6;
    }

    .feature-list {
        list-style: none;
        padding: 0;
        margin: 0;
        display: grid;
        grid-template-columns: repeat(2, 1fr);
        gap: 0.5rem;
    }

    .feature-list li {
        padding: 0.5rem;
        background-color: #f9fafb;
        border-radius: 6px;
        font-size: 0.9rem;
        color: #374151;
    }

    .process-section {
        margin-bottom: 2rem;
    }

    .process-section h3,
    .benefits-section h3,
    .tips-section h3 {
        margin: 0 0 1rem 0;
        font-size: 1.1rem;
        font-weight: 600;
        color: #111827;
    }

    .process-steps {
        display: flex;
        flex-direction: column;
        gap: 1rem;
    }

    .step {
        display: flex;
        align-items: flex-start;
        gap: 1rem;
    }

    .step-number {
        background: linear-gradient(135deg, #8a2be2, #9d3cf3);
        color: white;
        width: 32px;
        height: 32px;
        border-radius: 50%;
        display: flex;
        align-items: center;
        justify-content: center;
        font-weight: 600;
        font-size: 0.9rem;
        flex-shrink: 0;
    }

    .step-content h4 {
        margin: 0 0 0.25rem 0;
        font-size: 0.95rem;
        font-weight: 600;
        color: #111827;
    }

    .step-content p {
        margin: 0;
        color: #6b7280;
        font-size: 0.9rem;
        line-height: 1.5;
    }

    .benefits-section {
        margin-bottom: 2rem;
    }

    .benefits-grid {
        display: grid;
        grid-template-columns: repeat(auto-fit, minmax(200px, 1fr));
        gap: 1rem;
    }

    .benefit {
        display: flex;
        align-items: flex-start;
        gap: 0.75rem;
        padding: 1rem;
        background-color: #f9fafb;
        border-radius: 8px;
        border: 1px solid #e5e7eb;
    }

    .benefit-icon {
        font-size: 1.5rem;
        flex-shrink: 0;
    }

    .benefit-text h4 {
        margin: 0 0 0.25rem 0;
        font-size: 0.9rem;
        font-weight: 600;
        color: #111827;
    }

    .benefit-text p {
        margin: 0;
        color: #6b7280;
        font-size: 0.85rem;
        line-height: 1.4;
    }

    .tips-list {
        display: flex;
        flex-direction: column;
        gap: 0.75rem;
    }

    .tip {
        padding: 0.75rem;
        background-color: #fef3c7;
        border: 1px solid #fbbf24;
        border-radius: 6px;
        font-size: 0.9rem;
        line-height: 1.5;
        color: #92400e;
    }

    .tip strong {
        color: #78350f;
    }

    .modal-footer {
        padding: 1.5rem;
        border-top: 1px solid #e5e7eb;
        text-align: center;
    }

    .btn {
        padding: 0.6rem 1.5rem;
        border-radius: 6px;
        border: none;
        cursor: pointer;
        font-weight: 600;
        transition: all 0.2s ease;
    }

    .btn-primary {
        background: linear-gradient(135deg, #8a2be2, #9d3cf3);
        color: white;
    }

    .btn-primary:hover {
        background: linear-gradient(135deg, #9d3cf3, #b347f0);
        transform: translateY(-1px);
    }

    /* Dark theme support */
    :global(.dark-theme) .modal-content {
        background: #374151;
        color: #e5e7eb;
    }

    :global(.dark-theme) .modal-header {
        border-color: #4b5563;
    }

    :global(.dark-theme) .modal-header h2 {
        color: #e5e7eb;
    }

    :global(.dark-theme) .close-btn:hover {
        background-color: #4b5563;
    }

    :global(.dark-theme) .feature-list li {
        background-color: #4b5563;
        color: #d1d5db;
    }

    :global(.dark-theme) .benefit {
        background-color: #4b5563;
        border-color: #6b7280;
    }

    :global(.dark-theme) .tip {
        background-color: #451a03;
        border-color: #92400e;
        color: #fbbf24;
    }

    :global(.dark-theme) .modal-footer {
        border-color: #4b5563;
    }

    /* Responsive adjustments */
    @media (max-width: 640px) {
        .feature-list {
            grid-template-columns: 1fr;
        }

        .benefits-grid {
            grid-template-columns: 1fr;
        }

        .process-steps {
            gap: 1.5rem;
        }
    }
</style>