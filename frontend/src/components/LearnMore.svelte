<script lang="ts">
    export let topic: string;
    export let position: 'right' | 'left' | 'bottom' = 'right';

    let showHelp = false;

    const helpContent: Record<string, {title: string, content: string, learnMoreUrl?: string}> = {
        'duplicate-detection': {
            title: 'How We Find Duplicates',
            content: 'We compare images visually to find duplicates, even with different names, sizes, or slight edits. Each image gets a unique "fingerprint" based on its visual content.',
            learnMoreUrl: '#'
        },
        'ai-classification': {
            title: 'AI Auto-Categorization',
            content: 'Our AI automatically sorts images as photos, screenshots, logos, documents, and more. All analysis happens locally or through your chosen AI provider.',
            learnMoreUrl: '#'
        },
        'file-size-threshold': {
            title: 'Minimum File Size',
            content: 'Skip very small files that are likely thumbnails or icons. Common values: 100KB (skip tiny images), 1MB (photos only).',
        },
        'similarity-sensitivity': {
            title: 'Duplicate Detection Sensitivity',
            content: 'How strict the duplicate detection is. Lower values find more matches (including slight variations), higher values only find very similar images.',
        }
    };

    function toggleHelp(event: Event) {
        event.stopPropagation();
        showHelp = !showHelp;
    }

    function closeHelp() {
        showHelp = false;
    }

    // Close help when clicking outside
    function handleDocumentClick() {
        if (showHelp) {
            closeHelp();
        }
    }

    import { onMount, onDestroy } from 'svelte';

    onMount(() => {
        document.addEventListener('click', handleDocumentClick);
    });

    onDestroy(() => {
        document.removeEventListener('click', handleDocumentClick);
    });
</script>

<div class="learn-more-container">
    <button
        class="help-trigger"
        on:click={toggleHelp}
        aria-label="Learn more about {topic}"
        title="Learn more"
    >
        <svg class="help-icon" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
            <circle cx="12" cy="12" r="10"/>
            <path d="M9.09 9C9.3251 8.33167 9.78915 7.76811 10.4 7.40913C11.0108 7.05016 11.7289 6.91894 12.4272 7.03871C13.1255 7.15849 13.7588 7.52152 14.2151 8.06353C14.6713 8.60553 14.9211 9.29152 14.92 10C14.92 12 11.92 13 11.92 13"/>
            <path d="M12 17H12.01"/>
        </svg>
    </button>

    {#if showHelp && helpContent[topic]}
        <div class="help-popup {position}" on:click|stopPropagation>
            <div class="help-content">
                <div class="help-header">
                    <h4>{helpContent[topic].title}</h4>
                    <button class="close-btn" on:click={closeHelp} aria-label="Close help">
                        <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
                            <line x1="18" y1="6" x2="6" y2="18"/>
                            <line x1="6" y1="6" x2="18" y2="18"/>
                        </svg>
                    </button>
                </div>
                <p>{helpContent[topic].content}</p>
                {#if helpContent[topic].learnMoreUrl}
                    <a href={helpContent[topic].learnMoreUrl} class="learn-more-link">Learn More</a>
                {/if}
            </div>
        </div>
    {/if}
</div>

<style>
    .learn-more-container {
        position: relative;
        display: inline-block;
    }

    .help-trigger {
        background: none;
        border: none;
        cursor: pointer;
        padding: 4px;
        border-radius: 50%;
        transition: all 0.2s ease;
        display: flex;
        align-items: center;
        justify-content: center;
    }

    .help-trigger:hover {
        background-color: rgba(59, 130, 246, 0.1);
    }

    .help-icon {
        width: 16px;
        height: 16px;
        color: #6b7280;
    }

    .help-trigger:hover .help-icon {
        color: #3b82f6;
    }

    .help-popup {
        position: absolute;
        z-index: 50;
        min-width: 280px;
        max-width: 400px;
        background: white;
        border-radius: 8px;
        box-shadow: 0 10px 25px rgba(0, 0, 0, 0.1), 0 4px 6px rgba(0, 0, 0, 0.05);
        border: 1px solid rgba(0, 0, 0, 0.1);
        overflow: hidden;
        animation: helpFadeIn 0.2s ease-out;
    }

    .help-popup.right {
        left: 100%;
        top: 0;
        margin-left: 8px;
    }

    .help-popup.left {
        right: 100%;
        top: 0;
        margin-right: 8px;
    }

    .help-popup.bottom {
        top: 100%;
        left: 50%;
        transform: translateX(-50%);
        margin-top: 8px;
    }

    @keyframes helpFadeIn {
        from {
            opacity: 0;
            transform: translateY(-10px);
        }
        to {
            opacity: 1;
            transform: translateY(0);
        }
    }

    .help-content {
        padding: 16px;
    }

    .help-header {
        display: flex;
        justify-content: space-between;
        align-items: flex-start;
        margin-bottom: 8px;
    }

    .help-header h4 {
        margin: 0;
        font-size: 14px;
        font-weight: 600;
        color: #111827;
        line-height: 1.4;
        flex: 1;
        margin-right: 8px;
    }

    .close-btn {
        background: none;
        border: none;
        cursor: pointer;
        padding: 2px;
        border-radius: 4px;
        transition: background-color 0.2s ease;
        flex-shrink: 0;
    }

    .close-btn:hover {
        background-color: rgba(0, 0, 0, 0.05);
    }

    .close-btn svg {
        width: 14px;
        height: 14px;
        color: #6b7280;
    }

    .help-content p {
        margin: 0 0 12px 0;
        font-size: 13px;
        line-height: 1.5;
        color: #4b5563;
    }

    .learn-more-link {
        font-size: 12px;
        color: #3b82f6;
        text-decoration: none;
        font-weight: 500;
    }

    .learn-more-link:hover {
        text-decoration: underline;
    }

    /* Dark theme support */
    :global(.dark-theme) .help-popup {
        background: #374151;
        border-color: #4b5563;
    }

    :global(.dark-theme) .help-header h4 {
        color: #e5e7eb;
    }

    :global(.dark-theme) .help-content p {
        color: #d1d5db;
    }

    :global(.dark-theme) .close-btn:hover {
        background-color: rgba(255, 255, 255, 0.1);
    }

    :global(.dark-theme) .close-btn svg {
        color: #9ca3af;
    }

    :global(.dark-theme) .learn-more-link {
        color: #60a5fa;
    }
</style>