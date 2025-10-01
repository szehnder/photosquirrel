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
        aria-labelledby="ai-guide-title"
        tabindex="0"
    >
        <div class="modal-content" role="document">
            <div class="modal-header">
                <h2 id="ai-guide-title">🤖 AI Categorization Explained</h2>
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
                    <p>Our AI system analyzes each image's visual content to automatically sort your collection into useful categories:</p>
                    <div class="categories-grid">
                        <div class="category">📷 <strong>Photos</strong> - Personal pictures and photography</div>
                        <div class="category">📸 <strong>Screenshots</strong> - Screen captures and interface shots</div>
                        <div class="category">👥 <strong>People</strong> - Images containing faces or people</div>
                        <div class="category">🌿 <strong>Nature</strong> - Landscapes, plants, and outdoor scenes</div>
                        <div class="category">🏢 <strong>Logos</strong> - Brand logos and business graphics</div>
                        <div class="category">🔤 <strong>Documents</strong> - Text-heavy images and papers</div>
                        <div class="category">📊 <strong>Diagrams</strong> - Charts, graphs, and technical drawings</div>
                        <div class="category">🎨 <strong>Art</strong> - Artistic creations and illustrations</div>
                        <div class="category">📱 <strong>Icons</strong> - Small symbolic graphics</div>
                        <div class="category">📁 <strong>Other</strong> - Everything else that doesn't fit above</div>
                    </div>
                </div>

                <div class="process-section">
                    <h3>🔬 How It Works</h3>
                    <div class="process-steps">
                        <div class="step">
                            <div class="step-number">1</div>
                            <div class="step-content">
                                <h4>Visual Analysis</h4>
                                <p>AI examines colors, shapes, text, and objects in each image</p>
                            </div>
                        </div>
                        <div class="step">
                            <div class="step-number">2</div>
                            <div class="step-content">
                                <h4>Pattern Recognition</h4>
                                <p>Compares against trained models to identify image types</p>
                            </div>
                        </div>
                        <div class="step">
                            <div class="step-number">3</div>
                            <div class="step-content">
                                <h4>Smart Categorization</h4>
                                <p>Assigns the most appropriate category with confidence scoring</p>
                            </div>
                        </div>
                    </div>
                </div>

                <div class="benefits-section">
                    <h3>✨ Why This Helps</h3>
                    <div class="benefits-grid">
                        <div class="benefit">
                            <div class="benefit-icon">🎯</div>
                            <div class="benefit-text">
                                <h4>Quick Filtering</h4>
                                <p>Find specific types of images instantly</p>
                            </div>
                        </div>
                        <div class="benefit">
                            <div class="benefit-icon">📂</div>
                            <div class="benefit-text">
                                <h4>Better Organization</h4>
                                <p>Separate screenshots from photos automatically</p>
                            </div>
                        </div>
                        <div class="benefit">
                            <div class="benefit-icon">🚀</div>
                            <div class="benefit-text">
                                <h4>Save Time</h4>
                                <p>No manual sorting of thousands of images</p>
                            </div>
                        </div>
                    </div>
                </div>

                <div class="provider-section">
                    <h3>🛠️ AI Providers</h3>
                    <div class="providers-list">
                        <div class="provider">
                            <strong>OpenAI:</strong> Most accurate classification, great for mixed content
                        </div>
                        <div class="provider">
                            <strong>Google:</strong> Cost-effective with good performance
                        </div>
                        <div class="provider">
                            <strong>Anthropic:</strong> Balanced accuracy and reliability
                        </div>
                        <div class="provider">
                            <strong>Ollama (Local):</strong> Complete privacy, runs on your computer
                        </div>
                    </div>
                    <p class="provider-note">Configure your preferred provider in Settings ⚙️</p>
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
        max-width: 650px;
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

    .categories-grid {
        display: grid;
        grid-template-columns: repeat(2, 1fr);
        gap: 0.75rem;
        margin-top: 1rem;
    }

    .category {
        padding: 0.75rem;
        background-color: #f9fafb;
        border-radius: 6px;
        font-size: 0.85rem;
        color: #374151;
        border: 1px solid #e5e7eb;
    }

    .process-section {
        margin-bottom: 2rem;
    }

    .process-section h3,
    .benefits-section h3,
    .provider-section h3 {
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

    .provider-section {
        margin-bottom: 1rem;
    }

    .providers-list {
        display: flex;
        flex-direction: column;
        gap: 0.75rem;
        margin-bottom: 1rem;
    }

    .provider {
        padding: 0.75rem;
        background-color: #fef3c7;
        border: 1px solid #fbbf24;
        border-radius: 6px;
        font-size: 0.9rem;
        line-height: 1.5;
        color: #92400e;
    }

    .provider strong {
        color: #78350f;
    }

    .provider-note {
        font-size: 0.85rem;
        color: #6b7280;
        font-style: italic;
        text-align: center;
        margin: 0;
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

    :global(.dark-theme) .category {
        background-color: #4b5563;
        border-color: #6b7280;
        color: #d1d5db;
    }

    :global(.dark-theme) .benefit {
        background-color: #4b5563;
        border-color: #6b7280;
    }

    :global(.dark-theme) .provider {
        background-color: #451a03;
        border-color: #92400e;
        color: #fbbf24;
    }

    :global(.dark-theme) .modal-footer {
        border-color: #4b5563;
    }

    /* Responsive adjustments */
    @media (max-width: 640px) {
        .categories-grid {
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