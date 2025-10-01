<script lang="ts">
    import { models } from '../../wailsjs/go/models';
    import { formatFileSize } from '../lib/utils';
    import AdvancedConfidenceDisplay from './AdvancedConfidenceDisplay.svelte';
    import { onMount, onDestroy } from 'svelte';

    export let match: models.PotentialMatchDetails;
    export let onClose: () => void;
    export let onDecision: (decision: 'keep-original' | 'keep-match' | 'keep-both') => void;
    export let onNext: (() => void) | null = null;
    export let onPrevious: (() => void) | null = null;

    let decision: 'keep-original' | 'keep-match' | 'keep-both' | null = null;
    let showAdvancedDetails = false;
    let decisionApplied = false;
    let isFullscreen = false;
    let zoomLevel = 'fit';
    let panMode = false;
    let overlayMode = false;
    let overlayOpacity = 0.5;
    let syncPan = true;

    // Image viewer state
    let targetImageRef: HTMLImageElement;
    let matchImageRef: HTMLImageElement;
    let targetContainerRef: HTMLDivElement;
    let matchContainerRef: HTMLDivElement;

    // Pan state
    let targetPan = { x: 0, y: 0 };
    let matchPan = { x: 0, y: 0 };
    let isDragging = false;
    let dragStart = { x: 0, y: 0 };

    // Keyboard navigation
    const keyboardShortcuts = {
        'KeyJ': () => onNext?.(),
        'KeyK': () => onPrevious?.(),
        'ArrowLeft': () => focusImage('target'),
        'ArrowRight': () => focusImage('match'),
        'KeyZ': () => toggleZoom(),
        'KeyF': () => toggleFullscreen(),
        'Digit1': () => decision = 'keep-original',
        'Digit2': () => decision = 'keep-match',
        'Space': () => decision = 'keep-both',
        'Enter': () => handleApply(),
        'Escape': () => onClose(),
        'KeyO': () => toggleOverlay(),
        'KeyP': () => panMode = !panMode,
        'KeyS': () => syncPan = !syncPan
    };

    onMount(() => {
        document.addEventListener('keydown', handleKeydown);
        document.addEventListener('wheel', handleWheel, { passive: false });
        document.body.style.overflow = 'hidden';
    });

    onDestroy(() => {
        document.removeEventListener('keydown', handleKeydown);
        document.removeEventListener('wheel', handleWheel);
        document.body.style.overflow = '';
    });

    function handleKeydown(event: KeyboardEvent) {
        const handler = keyboardShortcuts[event.code as keyof typeof keyboardShortcuts];
        if (handler) {
            event.preventDefault();
            handler();
        }
    }

    function handleWheel(event: WheelEvent) {
        if (event.ctrlKey || event.metaKey) {
            event.preventDefault();
            const delta = event.deltaY > 0 ? -0.1 : 0.1;
            adjustZoom(delta);
        }
    }

    function handleApply() {
        if (decision) {
            decisionApplied = true;
            onDecision(decision);
            // Don't close immediately, let user see the result
            setTimeout(() => {
                onClose();
            }, 1500);
        }
    }

    function toggleZoom() {
        const levels = ['fit', 'fill', '100%', '200%', '400%'];
        const currentIndex = levels.indexOf(zoomLevel);
        zoomLevel = levels[(currentIndex + 1) % levels.length];
        applyZoom();
    }

    function adjustZoom(delta: number) {
        if (zoomLevel === 'fit' || zoomLevel === 'fill') {
            zoomLevel = '100%';
        }

        const currentZoom = parseInt(zoomLevel.replace('%', ''));
        const newZoom = Math.max(25, Math.min(800, currentZoom + (delta * 100)));
        zoomLevel = `${newZoom}%`;
        applyZoom();
    }

    function applyZoom() {
        if (!targetImageRef || !matchImageRef) return;

        let transform = '';
        switch (zoomLevel) {
            case 'fit':
                transform = 'scale(1)';
                break;
            case 'fill':
                transform = 'scale(1)';
                break;
            default:
                const scale = parseInt(zoomLevel.replace('%', '')) / 100;
                transform = `scale(${scale}) translate(${targetPan.x}px, ${targetPan.y}px)`;
                break;
        }

        targetImageRef.style.transform = transform;
        matchImageRef.style.transform = transform;
    }

    function toggleFullscreen() {
        isFullscreen = !isFullscreen;
        if (isFullscreen) {
            document.documentElement.requestFullscreen?.();
        } else {
            document.exitFullscreen?.();
        }
    }

    function focusImage(target: 'target' | 'match') {
        const container = target === 'target' ? targetContainerRef : matchContainerRef;
        container?.focus();
    }

    function toggleOverlay() {
        overlayMode = !overlayMode;
    }

    function handleMouseDown(event: MouseEvent) {
        if (!panMode) return;

        isDragging = true;
        dragStart = { x: event.clientX, y: event.clientY };
        event.preventDefault();
    }

    function handleMouseMove(event: MouseEvent) {
        if (!isDragging || !panMode) return;

        const deltaX = event.clientX - dragStart.x;
        const deltaY = event.clientY - dragStart.y;

        targetPan = { x: targetPan.x + deltaX, y: targetPan.y + deltaY };

        if (syncPan) {
            matchPan = { ...targetPan };
        }

        dragStart = { x: event.clientX, y: event.clientY };
        applyZoom();
    }

    function handleMouseUp() {
        isDragging = false;
    }

    function resetPan() {
        targetPan = { x: 0, y: 0 };
        matchPan = { x: 0, y: 0 };
        applyZoom();
    }

    function isImageMoved(imageId: number): boolean {
        return decisionApplied && match.moved_image_id === imageId;
    }

    function isImageSelected(imageId: number): boolean {
        return decisionApplied && match.selected_image_id === imageId;
    }

    // Quality analysis
    function getQualityScore(width: number, height: number, fileSize: number): number {
        const pixels = width * height;
        const bytesPerPixel = fileSize / pixels;

        // Higher bytes per pixel generally means better quality
        // This is a simplified heuristic
        if (bytesPerPixel > 3) return 4; // Excellent
        if (bytesPerPixel > 2) return 3; // Good
        if (bytesPerPixel > 1) return 2; // Fair
        return 1; // Poor
    }

    function getQualityLabel(score: number): string {
        const labels = ['Poor', 'Fair', 'Good', 'Excellent'];
        return labels[score - 1] || 'Unknown';
    }

    function getRecommendation(): string {
        const targetQuality = getQualityScore(match.target_width || 0, match.target_height || 0, match.target_filesize);
        const matchQuality = getQualityScore(match.match_width || 0, match.match_height || 0, match.match_filesize);

        if (targetQuality > matchQuality) {
            return 'Keep Original (better quality)';
        } else if (matchQuality > targetQuality) {
            return 'Keep Match (better quality)';
        } else if (match.target_filesize < match.match_filesize) {
            return 'Keep Original (smaller file)';
        } else {
            return 'Keep Match (smaller file)';
        }
    }
</script>

<svelte:window
    on:mousemove={handleMouseMove}
    on:mouseup={handleMouseUp}
/>

<div
    class="modal-overlay {isFullscreen ? 'fullscreen' : ''}"
    on:click={(e) => e.target === e.currentTarget && onClose()}
    role="presentation"
>
    <div
        class="modal-content comparison-modal {isFullscreen ? 'fullscreen-content' : ''}"
        role="dialog"
        aria-modal="true"
        aria-labelledby="modal-title"
        tabindex="-1"
    >
        <!-- Toolbar -->
        <div class="toolbar">
            <div class="toolbar-section">
                <h3 id="modal-title" class="text-xl font-semibold">Image Comparison</h3>
                <div class="similarity-score">
                    Similarity: {Math.round(match.similarity * 100)}%
                </div>
            </div>

            <div class="toolbar-section">
                <div class="control-group">
                    <label>Zoom:</label>
                    <select bind:value={zoomLevel} on:change={applyZoom} class="control-select">
                        <option value="fit">Fit</option>
                        <option value="fill">Fill</option>
                        <option value="100%">100%</option>
                        <option value="200%">200%</option>
                        <option value="400%">400%</option>
                    </select>
                </div>

                <button
                    class="toolbar-btn {panMode ? 'active' : ''}"
                    on:click={() => panMode = !panMode}
                    title="Toggle pan mode (P)"
                >
                    📐
                </button>

                <button
                    class="toolbar-btn {overlayMode ? 'active' : ''}"
                    on:click={toggleOverlay}
                    title="Toggle overlay mode (O)"
                >
                    🔄
                </button>

                <button
                    class="toolbar-btn {syncPan ? 'active' : ''}"
                    on:click={() => syncPan = !syncPan}
                    title="Sync pan (S)"
                >
                    🔗
                </button>

                <button
                    class="toolbar-btn"
                    on:click={resetPan}
                    title="Reset view"
                >
                    🎯
                </button>

                <button
                    class="toolbar-btn"
                    on:click={() => showAdvancedDetails = !showAdvancedDetails}
                    title="Toggle advanced details"
                >
                    📊
                </button>

                <button
                    class="toolbar-btn"
                    on:click={toggleFullscreen}
                    title="Toggle fullscreen (F)"
                >
                    {isFullscreen ? '🗗' : '🗖'}
                </button>
            </div>

            <div class="toolbar-section">
                <!-- Navigation buttons -->
                {#if onPrevious}
                    <button
                        class="nav-btn"
                        on:click={onPrevious}
                        title="Previous (K)"
                    >
                        ← Prev
                    </button>
                {/if}

                {#if onNext}
                    <button
                        class="nav-btn"
                        on:click={onNext}
                        title="Next (J)"
                    >
                        Next →
                    </button>
                {/if}

                <button
                    class="close-btn"
                    on:click={onClose}
                    title="Close (Esc)"
                >
                    ×
                </button>
            </div>
        </div>

        <!-- Advanced Details -->
        {#if showAdvancedDetails}
            <div class="advanced-panel">
                <AdvancedConfidenceDisplay {match} />

                <div class="quality-analysis">
                    <h5>Quality Analysis</h5>
                    <div class="grid grid-cols-2 gap-4">
                        <div>
                            <div class="quality-score">
                                Target: {getQualityLabel(getQualityScore(match.target_width || 0, match.target_height || 0, match.target_filesize))}
                            </div>
                        </div>
                        <div>
                            <div class="quality-score">
                                Match: {getQualityLabel(getQualityScore(match.match_width || 0, match.match_height || 0, match.match_filesize))}
                            </div>
                        </div>
                    </div>
                    <div class="recommendation">
                        🎯 Recommendation: {getRecommendation()}
                    </div>
                </div>
            </div>
        {/if}

        <!-- Overlay mode controls -->
        {#if overlayMode}
            <div class="overlay-controls">
                <label>Overlay Opacity:</label>
                <input
                    type="range"
                    min="0"
                    max="1"
                    step="0.1"
                    bind:value={overlayOpacity}
                    class="opacity-slider"
                />
            </div>
        {/if}

        <!-- Image comparison area -->
        <div class="comparison-area {overlayMode ? 'overlay-mode' : 'side-by-side'}">
            {#if overlayMode}
                <!-- Overlay mode -->
                <div class="overlay-container">
                    <div
                        class="image-container overlay-base"
                        bind:this={targetContainerRef}
                        on:mousedown={handleMouseDown}
                    >
                        {#if match.target_base64}
                            <img
                                bind:this={targetImageRef}
                                src={`data:image/jpeg;base64,${match.target_base64}`}
                                alt={match.target_filename}
                                class="comparison-image"
                                draggable="false"
                            />
                        {/if}
                    </div>

                    <div
                        class="image-container overlay-top"
                        style="opacity: {overlayOpacity}"
                    >
                        {#if match.match_base64}
                            <img
                                bind:this={matchImageRef}
                                src={`data:image/jpeg;base64,${match.match_base64}`}
                                alt={match.match_filename}
                                class="comparison-image"
                                draggable="false"
                            />
                        {/if}
                    </div>
                </div>
            {:else}
                <!-- Side-by-side mode -->
                <div class="image-grid">
                    <!-- Target Image -->
                    <div class="image-side">
                        <div class="image-header">
                            <h4>Original Image</h4>
                            {#if decision === 'keep-original' || decision === 'keep-both'}
                                <div class="selection-indicator {decision === 'keep-both' ? 'both' : 'selected'}">
                                    {decision === 'keep-both' ? '📋' : '✓'}
                                </div>
                            {/if}
                        </div>

                        <div
                            class="image-container"
                            bind:this={targetContainerRef}
                            on:mousedown={handleMouseDown}
                            tabindex="0"
                        >
                            {#if match.target_base64}
                                <img
                                    bind:this={targetImageRef}
                                    src={`data:image/jpeg;base64,${match.target_base64}`}
                                    alt={match.target_filename}
                                    class="comparison-image"
                                    draggable="false"
                                />
                            {:else}
                                <div class="no-preview">No preview available</div>
                            {/if}

                            {#if isImageMoved(match.target_id)}
                                <div class="moved-indicator">📁 Moved</div>
                            {/if}
                        </div>

                        <button
                            class="decision-btn {decision === 'keep-original' ? 'selected' : ''}"
                            on:click={() => decision = 'keep-original'}
                        >
                            Keep Original (1)
                        </button>

                        <div class="metadata">
                            <div><strong>File:</strong> {match.target_filename}</div>
                            <div class="path-truncated"><strong>Path:</strong> {match.target_filepath}</div>
                            <div><strong>Size:</strong> {formatFileSize(match.target_filesize)}</div>
                            {#if match.target_width && match.target_height}
                                <div><strong>Dimensions:</strong> {match.target_width} × {match.target_height}</div>
                            {/if}
                        </div>
                    </div>

                    <!-- Match Image -->
                    <div class="image-side">
                        <div class="image-header">
                            <h4>Matched Image</h4>
                            {#if decision === 'keep-match' || decision === 'keep-both'}
                                <div class="selection-indicator {decision === 'keep-both' ? 'both' : 'selected'}">
                                    {decision === 'keep-both' ? '📋' : '✓'}
                                </div>
                            {/if}
                        </div>

                        <div
                            class="image-container"
                            bind:this={matchContainerRef}
                            on:mousedown={handleMouseDown}
                            tabindex="0"
                        >
                            {#if match.match_base64}
                                <img
                                    bind:this={matchImageRef}
                                    src={`data:image/jpeg;base64,${match.match_base64}`}
                                    alt={match.match_filename}
                                    class="comparison-image"
                                    draggable="false"
                                />
                            {:else}
                                <div class="no-preview">No preview available</div>
                            {/if}

                            {#if isImageMoved(match.match_id)}
                                <div class="moved-indicator">📁 Moved</div>
                            {/if}
                        </div>

                        <button
                            class="decision-btn {decision === 'keep-match' ? 'selected' : ''}"
                            on:click={() => decision = 'keep-match'}
                        >
                            Keep Match (2)
                        </button>

                        <div class="metadata">
                            <div><strong>File:</strong> {match.match_filename}</div>
                            <div class="path-truncated"><strong>Path:</strong> {match.match_filepath}</div>
                            <div><strong>Size:</strong> {formatFileSize(match.match_filesize)}</div>
                            {#if match.match_width && match.match_height}
                                <div><strong>Dimensions:</strong> {match.match_width} × {match.match_height}</div>
                            {/if}
                        </div>
                    </div>
                </div>
            {/if}
        </div>

        <!-- Action buttons -->
        <div class="action-bar">
            <button
                class="action-btn keep-both {decision === 'keep-both' ? 'selected' : ''}"
                on:click={() => decision = 'keep-both'}
            >
                📋 Keep Both (Space)
            </button>

            <button
                class="action-btn apply {!decision ? 'disabled' : ''}"
                on:click={handleApply}
                disabled={!decision}
            >
                ✓ Apply Decision (Enter)
            </button>
        </div>

        <!-- Keyboard shortcuts help -->
        <div class="shortcuts-hint">
            <details>
                <summary>Keyboard Shortcuts</summary>
                <div class="shortcuts-grid">
                    <div>J/K: Next/Previous</div>
                    <div>←/→: Focus left/right</div>
                    <div>1/2: Keep left/right</div>
                    <div>Space: Keep both</div>
                    <div>Z: Toggle zoom</div>
                    <div>F: Fullscreen</div>
                    <div>O: Overlay mode</div>
                    <div>P: Pan mode</div>
                    <div>S: Sync pan</div>
                    <div>Esc: Close</div>
                </div>
            </details>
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
        background-color: rgba(0, 0, 0, 0.9);
        display: flex;
        justify-content: center;
        align-items: center;
        z-index: 10000;
    }

    .modal-overlay.fullscreen {
        background-color: rgba(0, 0, 0, 1);
    }

    .modal-content {
        background: #1a1a1a;
        color: white;
        border-radius: 8px;
        width: 95vw;
        height: 90vh;
        max-width: none;
        display: flex;
        flex-direction: column;
        overflow: hidden;
    }

    .modal-content.fullscreen-content {
        width: 100vw;
        height: 100vh;
        border-radius: 0;
    }

    .toolbar {
        display: flex;
        justify-content: space-between;
        align-items: center;
        padding: 12px 16px;
        background: #2a2a2a;
        border-bottom: 1px solid #404040;
        flex-shrink: 0;
    }

    .toolbar-section {
        display: flex;
        align-items: center;
        gap: 12px;
    }

    .similarity-score {
        background: #4a90e2;
        color: white;
        padding: 4px 8px;
        border-radius: 4px;
        font-size: 12px;
        font-weight: bold;
    }

    .control-group {
        display: flex;
        align-items: center;
        gap: 6px;
        font-size: 12px;
    }

    .control-select {
        background: #3a3a3a;
        color: white;
        border: 1px solid #555;
        border-radius: 4px;
        padding: 2px 6px;
        font-size: 12px;
    }

    .toolbar-btn, .nav-btn {
        background: #3a3a3a;
        border: 1px solid #555;
        color: white;
        padding: 6px 8px;
        border-radius: 4px;
        cursor: pointer;
        font-size: 12px;
        transition: all 0.2s;
    }

    .toolbar-btn:hover, .nav-btn:hover {
        background: #4a4a4a;
    }

    .toolbar-btn.active {
        background: #4a90e2;
        border-color: #4a90e2;
    }

    .close-btn {
        background: #e74c3c;
        border: none;
        color: white;
        width: 28px;
        height: 28px;
        border-radius: 4px;
        cursor: pointer;
        font-size: 18px;
        font-weight: bold;
        display: flex;
        align-items: center;
        justify-content: center;
    }

    .advanced-panel {
        padding: 16px;
        background: #2a2a2a;
        border-bottom: 1px solid #404040;
        flex-shrink: 0;
    }

    .quality-analysis {
        margin-top: 16px;
    }

    .quality-analysis h5 {
        margin: 0 0 8px 0;
        font-size: 14px;
        font-weight: bold;
    }

    .quality-score {
        font-size: 12px;
        padding: 4px 8px;
        background: #3a3a3a;
        border-radius: 4px;
    }

    .recommendation {
        margin-top: 8px;
        padding: 8px;
        background: #2a4a2a;
        border-radius: 4px;
        font-size: 12px;
        font-weight: bold;
    }

    .overlay-controls {
        padding: 8px 16px;
        background: #2a2a2a;
        border-bottom: 1px solid #404040;
        display: flex;
        align-items: center;
        gap: 12px;
        font-size: 12px;
        flex-shrink: 0;
    }

    .opacity-slider {
        width: 120px;
    }

    .comparison-area {
        flex: 1;
        overflow: hidden;
        position: relative;
    }

    .overlay-container {
        position: relative;
        width: 100%;
        height: 100%;
    }

    .overlay-base, .overlay-top {
        position: absolute;
        top: 0;
        left: 0;
        width: 100%;
        height: 100%;
    }

    .image-grid {
        display: grid;
        grid-template-columns: 1fr 1fr;
        height: 100%;
        gap: 1px;
        background: #404040;
    }

    .image-side {
        background: #2a2a2a;
        display: flex;
        flex-direction: column;
        overflow: hidden;
    }

    .image-header {
        display: flex;
        justify-content: space-between;
        align-items: center;
        padding: 8px 12px;
        background: #3a3a3a;
        border-bottom: 1px solid #404040;
        flex-shrink: 0;
    }

    .image-header h4 {
        margin: 0;
        font-size: 14px;
        font-weight: bold;
    }

    .selection-indicator {
        width: 24px;
        height: 24px;
        border-radius: 50%;
        display: flex;
        align-items: center;
        justify-content: center;
        font-size: 12px;
        font-weight: bold;
    }

    .selection-indicator.selected {
        background: #27ae60;
        color: white;
    }

    .selection-indicator.both {
        background: #3498db;
        color: white;
    }

    .image-container {
        flex: 1;
        display: flex;
        align-items: center;
        justify-content: center;
        background: #1a1a1a;
        position: relative;
        overflow: hidden;
        cursor: var(--cursor, default);
    }

    .image-container:focus {
        outline: 2px solid #4a90e2;
        outline-offset: -2px;
    }

    .comparison-image {
        max-width: 100%;
        max-height: 100%;
        object-fit: contain;
        transition: transform 0.2s ease;
        user-select: none;
    }

    .no-preview {
        color: #666;
        font-size: 14px;
    }

    .moved-indicator {
        position: absolute;
        top: 8px;
        left: 8px;
        background: #f39c12;
        color: white;
        padding: 4px 8px;
        border-radius: 4px;
        font-size: 12px;
        font-weight: bold;
    }

    .decision-btn {
        margin: 8px;
        padding: 8px 16px;
        background: #3a3a3a;
        border: 1px solid #555;
        color: white;
        border-radius: 4px;
        cursor: pointer;
        font-size: 12px;
        transition: all 0.2s;
        flex-shrink: 0;
    }

    .decision-btn:hover {
        background: #4a4a4a;
    }

    .decision-btn.selected {
        background: #27ae60;
        border-color: #27ae60;
    }

    .metadata {
        padding: 8px 12px;
        background: #2a2a2a;
        font-size: 11px;
        line-height: 1.4;
        flex-shrink: 0;
    }

    .metadata > div {
        margin-bottom: 4px;
    }

    .path-truncated {
        white-space: nowrap;
        overflow: hidden;
        text-overflow: ellipsis;
        max-width: 300px;
    }

    .action-bar {
        display: flex;
        justify-content: center;
        gap: 16px;
        padding: 16px;
        background: #2a2a2a;
        border-top: 1px solid #404040;
        flex-shrink: 0;
    }

    .action-btn {
        padding: 12px 24px;
        border: none;
        border-radius: 6px;
        font-size: 14px;
        font-weight: bold;
        cursor: pointer;
        transition: all 0.2s;
    }

    .action-btn.keep-both {
        background: #3498db;
        color: white;
    }

    .action-btn.keep-both.selected {
        background: #2980b9;
    }

    .action-btn.apply {
        background: #27ae60;
        color: white;
    }

    .action-btn.apply:hover:not(.disabled) {
        background: #219a52;
    }

    .action-btn.disabled {
        background: #555;
        color: #999;
        cursor: not-allowed;
    }

    .shortcuts-hint {
        position: absolute;
        bottom: 8px;
        right: 8px;
        font-size: 11px;
        opacity: 0.7;
    }

    .shortcuts-hint summary {
        cursor: pointer;
        padding: 4px 8px;
        background: #2a2a2a;
        border-radius: 4px;
    }

    .shortcuts-grid {
        display: grid;
        grid-template-columns: repeat(2, 1fr);
        gap: 4px;
        padding: 8px;
        background: #2a2a2a;
        border-radius: 4px;
        margin-top: 4px;
        min-width: 200px;
    }

    /* Pan mode cursor */
    :global(.pan-mode) .image-container {
        --cursor: grab;
    }

    :global(.pan-mode.dragging) .image-container {
        --cursor: grabbing;
    }
</style>