<script lang="ts">
    import { onMount, createEventDispatcher } from 'svelte';
    import { models } from '../../wailsjs/go/models';
    import { formatFileSize } from '../lib/utils';

    export let image: models.ImageFile;
    export let size: 'small' | 'medium' | 'large' = 'medium';
    export let selected = false;
    export let showMetadata = true;
    export let showOverlay = true;
    export let lazy = true;
    export let quality: 'low' | 'medium' | 'high' = 'medium';

    const dispatch = createEventDispatcher();

    let thumbnailRef: HTMLDivElement;
    let imageRef: HTMLImageElement;
    let loaded = false;
    let error = false;
    let hovered = false;
    let contextMenuVisible = false;
    let contextMenuPosition = { x: 0, y: 0 };

    const sizeClasses = {
        small: 'w-24 h-24',
        medium: 'w-32 h-32',
        large: 'w-48 h-48'
    };

    const qualityParams = {
        low: 'w=150&h=150&q=60',
        medium: 'w=300&h=300&q=80',
        high: 'w=600&h=600&q=95'
    };

    onMount(() => {
        if (!lazy) {
            loadImage();
            return;
        }

        const observer = new IntersectionObserver(
            (entries) => {
                entries.forEach((entry) => {
                    if (entry.isIntersecting) {
                        loadImage();
                        observer.unobserve(entry.target);
                    }
                });
            },
            {
                rootMargin: '50px',
                threshold: 0.1
            }
        );

        if (thumbnailRef) {
            observer.observe(thumbnailRef);
        }

        return () => {
            observer.disconnect();
        };
    });

    function loadImage() {
        if (loaded || error) return;

        // Simulate thumbnail URL generation
        const thumbnailUrl = `/api/thumbnails/${image.id}?${qualityParams[quality]}`;

        const img = new Image();
        img.onload = () => {
            loaded = true;
            error = false;
        };
        img.onerror = () => {
            error = true;
            loaded = false;
        };
        img.src = thumbnailUrl;
    }

    function handleClick(event: MouseEvent) {
        if (event.ctrlKey || event.metaKey) {
            dispatch('select', { image, multi: true });
        } else if (event.shiftKey) {
            dispatch('select', { image, range: true });
        } else {
            dispatch('click', { image, event });
        }
    }

    function handleDoubleClick() {
        dispatch('open', { image });
    }

    function handleContextMenu(event: MouseEvent) {
        event.preventDefault();
        contextMenuPosition = { x: event.clientX, y: event.clientY };
        contextMenuVisible = true;
        dispatch('contextmenu', { image, position: contextMenuPosition });
    }

    function handleKeydown(event: KeyboardEvent) {
        switch (event.key) {
            case 'Enter':
            case ' ':
                event.preventDefault();
                dispatch('open', { image });
                break;
            case 'Delete':
            case 'Backspace':
                event.preventDefault();
                dispatch('delete', { image });
                break;
        }
    }

    function getClassificationColor(classification: string): string {
        const colors = {
            'photo': '#4CAF50',
            'screenshot': '#2196F3',
            'document': '#FF9800',
            'logo': '#9C27B0',
            'icon': '#E91E63',
            'diagram': '#607D8B',
            'art': '#795548',
            'people': '#FF5722',
            'nature': '#8BC34A',
            'other': '#9E9E9E'
        };
        return colors[classification as keyof typeof colors] || colors.other;
    }

    function formatDate(dateString: string): string {
        return new Date(dateString).toLocaleDateString();
    }

    // Context menu actions
    const contextMenuActions = [
        { label: 'Open', action: () => dispatch('open', { image }) },
        { label: 'Select', action: () => dispatch('select', { image }) },
        { label: 'Copy Path', action: () => navigator.clipboard.writeText(image.path) },
        { label: 'Show in Folder', action: () => dispatch('showInFolder', { image }) },
        { separator: true },
        { label: 'Classify', action: () => dispatch('classify', { image }) },
        { label: 'Find Similar', action: () => dispatch('findSimilar', { image }) },
        { separator: true },
        { label: 'Delete', action: () => dispatch('delete', { image }), danger: true }
    ];

    function executeContextAction(action: () => void) {
        contextMenuVisible = false;
        action();
    }

    // Close context menu on outside click
    function handleDocumentClick() {
        contextMenuVisible = false;
    }

    onMount(() => {
        document.addEventListener('click', handleDocumentClick);
        return () => document.removeEventListener('click', handleDocumentClick);
    });
</script>

<div
    bind:this={thumbnailRef}
    class="thumbnail-container {sizeClasses[size]} {selected ? 'selected' : ''}"
    role="button"
    tabindex="0"
    on:click={handleClick}
    on:dblclick={handleDoubleClick}
    on:contextmenu={handleContextMenu}
    on:keydown={handleKeydown}
    on:mouseenter={() => hovered = true}
    on:mouseleave={() => hovered = false}
>
    <!-- Image area -->
    <div class="image-area">
        {#if loaded}
            <img
                bind:this={imageRef}
                src={`/api/thumbnails/${image.id}?${qualityParams[quality]}`}
                alt={image.filename}
                class="thumbnail-image"
                loading={lazy ? 'lazy' : 'eager'}
                draggable="false"
            />
        {:else if error}
            <div class="error-placeholder">
                <div class="error-icon">⚠️</div>
                <div class="error-text">Failed to load</div>
            </div>
        {:else}
            <div class="loading-placeholder">
                <div class="loading-spinner"></div>
            </div>
        {/if}

        <!-- Overlay information -->
        {#if showOverlay && (hovered || selected)}
            <div class="overlay">
                <!-- Selection indicator -->
                {#if selected}
                    <div class="selection-indicator">✓</div>
                {/if}

                <!-- Classification badge -->
                {#if image.classification}
                    <div
                        class="classification-badge"
                        style="background-color: {getClassificationColor(image.classification)}"
                    >
                        {image.classification}
                    </div>
                {/if}

                <!-- Quick actions -->
                {#if hovered}
                    <div class="quick-actions">
                        <button
                            class="quick-action"
                            on:click|stopPropagation={() => dispatch('preview', { image })}
                            title="Quick preview"
                        >
                            👁️
                        </button>
                        <button
                            class="quick-action"
                            on:click|stopPropagation={() => dispatch('select', { image })}
                            title="Select/deselect"
                        >
                            {selected ? '☑️' : '☐'}
                        </button>
                        <button
                            class="quick-action"
                            on:click|stopPropagation={() => dispatch('star', { image })}
                            title="Star/unstar"
                        >
                            {image.starred ? '⭐' : '☆'}
                        </button>
                    </div>
                {/if}

                <!-- File info -->
                {#if hovered && showMetadata}
                    <div class="file-info">
                        <div class="file-size">{formatFileSize(image.size)}</div>
                        {#if image.width && image.height}
                            <div class="dimensions">{image.width}×{image.height}</div>
                        {/if}
                    </div>
                {/if}
            </div>
        {/if}

        <!-- Progress indicator for operations -->
        {#if image.processing}
            <div class="progress-overlay">
                <div class="progress-bar">
                    <div
                        class="progress-fill"
                        style="width: {image.progress || 0}%"
                    ></div>
                </div>
                <div class="progress-text">{image.operation || 'Processing...'}</div>
            </div>
        {/if}
    </div>

    <!-- Metadata section -->
    {#if showMetadata && size !== 'small'}
        <div class="metadata-section">
            <div class="filename" title={image.filename}>
                {image.filename}
            </div>
            {#if image.created_at}
                <div class="date">
                    {formatDate(image.created_at)}
                </div>
            {/if}
            {#if image.classification_confidence}
                <div class="confidence">
                    {Math.round(image.classification_confidence * 100)}% confident
                </div>
            {/if}
        </div>
    {/if}
</div>

<!-- Context Menu -->
{#if contextMenuVisible}
    <div
        class="context-menu"
        style="left: {contextMenuPosition.x}px; top: {contextMenuPosition.y}px"
        on:click|stopPropagation
    >
        {#each contextMenuActions as action}
            {#if action.separator}
                <div class="context-separator"></div>
            {:else}
                <button
                    class="context-action {action.danger ? 'danger' : ''}"
                    on:click={() => executeContextAction(action.action)}
                >
                    {action.label}
                </button>
            {/if}
        {/each}
    </div>
{/if}

<style>
    .thumbnail-container {
        position: relative;
        border: 2px solid transparent;
        border-radius: 8px;
        overflow: hidden;
        cursor: pointer;
        transition: all 0.2s ease;
        background: var(--surface-2);
        display: flex;
        flex-direction: column;
    }

    .thumbnail-container:hover {
        border-color: var(--primary-300);
        box-shadow: 0 4px 12px rgba(0, 0, 0, 0.15);
        transform: translateY(-2px);
    }

    .thumbnail-container:focus {
        outline: none;
        border-color: var(--primary-500);
        box-shadow: 0 0 0 3px rgba(var(--primary-500-rgb), 0.3);
    }

    .thumbnail-container.selected {
        border-color: var(--primary-500);
        background: var(--primary-50);
    }

    .image-area {
        position: relative;
        flex: 1;
        background: var(--surface-1);
        display: flex;
        align-items: center;
        justify-content: center;
        overflow: hidden;
    }

    .thumbnail-image {
        width: 100%;
        height: 100%;
        object-fit: cover;
        transition: transform 0.2s ease;
    }

    .thumbnail-container:hover .thumbnail-image {
        transform: scale(1.05);
    }

    .loading-placeholder {
        display: flex;
        align-items: center;
        justify-content: center;
        width: 100%;
        height: 100%;
        background: var(--surface-200);
    }

    .loading-spinner {
        width: 20px;
        height: 20px;
        border: 2px solid var(--surface-300);
        border-top: 2px solid var(--primary-500);
        border-radius: 50%;
        animation: spin 1s linear infinite;
    }

    @keyframes spin {
        0% { transform: rotate(0deg); }
        100% { transform: rotate(360deg); }
    }

    .error-placeholder {
        display: flex;
        flex-direction: column;
        align-items: center;
        justify-content: center;
        width: 100%;
        height: 100%;
        background: var(--surface-200);
        color: var(--text-secondary);
    }

    .error-icon {
        font-size: 24px;
        margin-bottom: 4px;
    }

    .error-text {
        font-size: 12px;
        text-align: center;
    }

    .overlay {
        position: absolute;
        top: 0;
        left: 0;
        right: 0;
        bottom: 0;
        background: linear-gradient(to bottom, transparent 0%, rgba(0, 0, 0, 0.7) 100%);
        display: flex;
        flex-direction: column;
        justify-content: space-between;
        padding: 8px;
        opacity: 0;
        transition: opacity 0.2s ease;
    }

    .thumbnail-container:hover .overlay,
    .thumbnail-container.selected .overlay {
        opacity: 1;
    }

    .selection-indicator {
        position: absolute;
        top: 8px;
        right: 8px;
        width: 20px;
        height: 20px;
        background: var(--primary-500);
        color: white;
        border-radius: 50%;
        display: flex;
        align-items: center;
        justify-content: center;
        font-size: 12px;
        font-weight: bold;
    }

    .classification-badge {
        position: absolute;
        top: 8px;
        left: 8px;
        padding: 2px 6px;
        border-radius: 12px;
        font-size: 10px;
        font-weight: bold;
        color: white;
        text-transform: capitalize;
    }

    .quick-actions {
        position: absolute;
        top: 50%;
        left: 50%;
        transform: translate(-50%, -50%);
        display: flex;
        gap: 8px;
    }

    .quick-action {
        width: 32px;
        height: 32px;
        background: rgba(0, 0, 0, 0.7);
        border: none;
        border-radius: 50%;
        color: white;
        cursor: pointer;
        display: flex;
        align-items: center;
        justify-content: center;
        transition: all 0.2s ease;
        backdrop-filter: blur(4px);
    }

    .quick-action:hover {
        background: rgba(0, 0, 0, 0.9);
        transform: scale(1.1);
    }

    .file-info {
        position: absolute;
        bottom: 8px;
        right: 8px;
        background: rgba(0, 0, 0, 0.7);
        color: white;
        padding: 4px 8px;
        border-radius: 4px;
        font-size: 10px;
        text-align: right;
        backdrop-filter: blur(4px);
    }

    .progress-overlay {
        position: absolute;
        bottom: 0;
        left: 0;
        right: 0;
        background: rgba(0, 0, 0, 0.8);
        color: white;
        padding: 8px;
        text-align: center;
    }

    .progress-bar {
        width: 100%;
        height: 4px;
        background: rgba(255, 255, 255, 0.3);
        border-radius: 2px;
        overflow: hidden;
        margin-bottom: 4px;
    }

    .progress-fill {
        height: 100%;
        background: var(--primary-500);
        transition: width 0.3s ease;
    }

    .progress-text {
        font-size: 10px;
    }

    .metadata-section {
        padding: 8px;
        background: var(--surface-1);
        border-top: 1px solid var(--surface-200);
    }

    .filename {
        font-size: 12px;
        font-weight: 500;
        color: var(--text-primary);
        white-space: nowrap;
        overflow: hidden;
        text-overflow: ellipsis;
        margin-bottom: 4px;
    }

    .date {
        font-size: 10px;
        color: var(--text-secondary);
        margin-bottom: 2px;
    }

    .confidence {
        font-size: 10px;
        color: var(--text-tertiary);
    }

    /* Context Menu */
    .context-menu {
        position: fixed;
        background: var(--surface-1);
        border: 1px solid var(--surface-200);
        border-radius: 6px;
        box-shadow: 0 8px 24px rgba(0, 0, 0, 0.15);
        z-index: 10000;
        min-width: 160px;
        padding: 4px 0;
    }

    .context-action {
        width: 100%;
        padding: 8px 16px;
        background: none;
        border: none;
        text-align: left;
        font-size: 13px;
        color: var(--text-primary);
        cursor: pointer;
        transition: background-color 0.2s ease;
    }

    .context-action:hover {
        background: var(--surface-100);
    }

    .context-action.danger {
        color: var(--error-500);
    }

    .context-action.danger:hover {
        background: var(--error-50);
    }

    .context-separator {
        height: 1px;
        background: var(--surface-200);
        margin: 4px 0;
    }

    /* Responsive adjustments */
    @media (max-width: 768px) {
        .quick-actions {
            gap: 4px;
        }

        .quick-action {
            width: 28px;
            height: 28px;
        }

        .metadata-section {
            padding: 6px;
        }

        .filename {
            font-size: 11px;
        }
    }
</style>