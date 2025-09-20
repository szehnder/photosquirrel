<script lang="ts">
    import { onMount, onDestroy, createEventDispatcher } from 'svelte';
    import { models } from '../../wailsjs/go/models';
    import ThumbnailViewer from './ThumbnailViewer.svelte';

    export let items: models.ImageFile[] = [];
    export let itemHeight = 200;
    export let itemWidth = 200;
    export let gap = 16;
    export let overscan = 5;
    export let loading = false;
    export let hasMore = true;
    export let selectedItems: Set<string> = new Set();
    export let viewMode: 'grid' | 'list' = 'grid';

    const dispatch = createEventDispatcher();

    let containerRef: HTMLDivElement;
    let scrollContainer: HTMLDivElement;
    let containerWidth = 0;
    let containerHeight = 0;
    let scrollTop = 0;
    let scrollLeft = 0;

    let isSelecting = false;
    let selectionStart = { x: 0, y: 0 };
    let selectionEnd = { x: 0, y: 0 };
    let selectionBox = { x: 0, y: 0, width: 0, height: 0 };

    // Calculate grid layout
    $: itemsPerRow = Math.max(1, Math.floor((containerWidth + gap) / (itemWidth + gap)));
    $: totalRows = Math.ceil(items.length / itemsPerRow);
    $: totalHeight = totalRows * (itemHeight + gap) - gap;

    // Calculate visible range
    $: startRow = Math.max(0, Math.floor(scrollTop / (itemHeight + gap)) - overscan);
    $: endRow = Math.min(totalRows - 1, Math.ceil((scrollTop + containerHeight) / (itemHeight + gap)) + overscan);
    $: visibleItems = getVisibleItems(startRow, endRow);

    function getVisibleItems(start: number, end: number) {
        const visible = [];
        for (let row = start; row <= end; row++) {
            for (let col = 0; col < itemsPerRow; col++) {
                const index = row * itemsPerRow + col;
                if (index < items.length) {
                    const item = items[index];
                    const x = col * (itemWidth + gap);
                    const y = row * (itemHeight + gap);
                    visible.push({
                        item,
                        index,
                        x,
                        y,
                        selected: selectedItems.has(item.id)
                    });
                }
            }
        }
        return visible;
    }

    let resizeObserver: ResizeObserver;

    onMount(() => {
        resizeObserver = new ResizeObserver((entries) => {
            for (const entry of entries) {
                containerWidth = entry.contentRect.width;
                containerHeight = entry.contentRect.height;
            }
        });

        if (containerRef) {
            resizeObserver.observe(containerRef);
        }

        // Add scroll listener with passive flag for better performance
        scrollContainer?.addEventListener('scroll', handleScroll, { passive: true });

        return () => {
            resizeObserver?.disconnect();
            scrollContainer?.removeEventListener('scroll', handleScroll);
        };
    });

    onDestroy(() => {
        resizeObserver?.disconnect();
    });

    function handleScroll() {
        scrollTop = scrollContainer.scrollTop;
        scrollLeft = scrollContainer.scrollLeft;

        // Check if we need to load more items
        const scrollPercentage = (scrollTop + containerHeight) / totalHeight;
        if (scrollPercentage > 0.8 && hasMore && !loading) {
            dispatch('loadMore');
        }
    }

    function handleItemClick(event: CustomEvent) {
        const { item, multi, range } = event.detail;

        if (multi) {
            // Ctrl/Cmd click - toggle selection
            if (selectedItems.has(item.id)) {
                selectedItems.delete(item.id);
            } else {
                selectedItems.add(item.id);
            }
            selectedItems = new Set(selectedItems);
        } else if (range) {
            // Shift click - range selection
            handleRangeSelection(item);
        } else {
            // Regular click - single selection
            selectedItems = new Set([item.id]);
        }

        dispatch('selectionChange', { selectedItems: Array.from(selectedItems) });
    }

    function handleRangeSelection(targetItem: models.ImageFile) {
        const targetIndex = items.findIndex(item => item.id === targetItem.id);
        if (targetIndex === -1) return;

        // Find the last selected item
        const selectedIds = Array.from(selectedItems);
        if (selectedIds.length === 0) {
            selectedItems = new Set([targetItem.id]);
            return;
        }

        const lastSelectedIndex = items.findIndex(item => selectedIds.includes(item.id));
        if (lastSelectedIndex === -1) return;

        // Select range
        const startIndex = Math.min(lastSelectedIndex, targetIndex);
        const endIndex = Math.max(lastSelectedIndex, targetIndex);

        for (let i = startIndex; i <= endIndex; i++) {
            selectedItems.add(items[i].id);
        }

        selectedItems = new Set(selectedItems);
    }

    function handleMouseDown(event: MouseEvent) {
        if (event.target !== scrollContainer && event.target !== containerRef) return;

        isSelecting = true;
        const rect = scrollContainer.getBoundingClientRect();
        selectionStart = {
            x: event.clientX - rect.left + scrollLeft,
            y: event.clientY - rect.top + scrollTop
        };
        selectionEnd = { ...selectionStart };

        event.preventDefault();
    }

    function handleMouseMove(event: MouseEvent) {
        if (!isSelecting) return;

        const rect = scrollContainer.getBoundingClientRect();
        selectionEnd = {
            x: event.clientX - rect.left + scrollLeft,
            y: event.clientY - rect.top + scrollTop
        };

        updateSelectionBox();
        updateSelection();
    }

    function handleMouseUp() {
        if (isSelecting) {
            isSelecting = false;
            dispatch('selectionChange', { selectedItems: Array.from(selectedItems) });
        }
    }

    function updateSelectionBox() {
        const minX = Math.min(selectionStart.x, selectionEnd.x);
        const minY = Math.min(selectionStart.y, selectionEnd.y);
        const maxX = Math.max(selectionStart.x, selectionEnd.x);
        const maxY = Math.max(selectionStart.y, selectionEnd.y);

        selectionBox = {
            x: minX,
            y: minY,
            width: maxX - minX,
            height: maxY - minY
        };
    }

    function updateSelection() {
        const newSelection = new Set<string>();

        for (let i = 0; i < items.length; i++) {
            const row = Math.floor(i / itemsPerRow);
            const col = i % itemsPerRow;
            const x = col * (itemWidth + gap);
            const y = row * (itemHeight + gap);

            // Check if item intersects with selection box
            if (
                x < selectionBox.x + selectionBox.width &&
                x + itemWidth > selectionBox.x &&
                y < selectionBox.y + selectionBox.height &&
                y + itemHeight > selectionBox.y
            ) {
                newSelection.add(items[i].id);
            }
        }

        selectedItems = newSelection;
    }

    // Keyboard navigation
    function handleKeyDown(event: KeyboardEvent) {
        const selectedArray = Array.from(selectedItems);
        if (selectedArray.length === 0) return;

        const currentIndex = items.findIndex(item => item.id === selectedArray[selectedArray.length - 1]);
        if (currentIndex === -1) return;

        let newIndex = currentIndex;

        switch (event.key) {
            case 'ArrowRight':
                newIndex = Math.min(items.length - 1, currentIndex + 1);
                break;
            case 'ArrowLeft':
                newIndex = Math.max(0, currentIndex - 1);
                break;
            case 'ArrowDown':
                newIndex = Math.min(items.length - 1, currentIndex + itemsPerRow);
                break;
            case 'ArrowUp':
                newIndex = Math.max(0, currentIndex - itemsPerRow);
                break;
            case 'Home':
                newIndex = 0;
                break;
            case 'End':
                newIndex = items.length - 1;
                break;
            case 'PageDown':
                newIndex = Math.min(items.length - 1, currentIndex + itemsPerRow * 5);
                break;
            case 'PageUp':
                newIndex = Math.max(0, currentIndex - itemsPerRow * 5);
                break;
            case 'a':
                if (event.ctrlKey || event.metaKey) {
                    event.preventDefault();
                    selectedItems = new Set(items.map(item => item.id));
                    dispatch('selectionChange', { selectedItems: Array.from(selectedItems) });
                    return;
                }
                break;
            case 'Escape':
                selectedItems = new Set();
                dispatch('selectionChange', { selectedItems: [] });
                return;
            default:
                return;
        }

        if (newIndex !== currentIndex) {
            event.preventDefault();

            if (event.shiftKey) {
                // Range selection
                handleRangeSelection(items[newIndex]);
            } else {
                // Single selection
                selectedItems = new Set([items[newIndex].id]);
            }

            // Scroll to make sure the new selection is visible
            scrollToItem(newIndex);
            dispatch('selectionChange', { selectedItems: Array.from(selectedItems) });
        }
    }

    function scrollToItem(index: number) {
        const row = Math.floor(index / itemsPerRow);
        const itemTop = row * (itemHeight + gap);
        const itemBottom = itemTop + itemHeight;

        if (itemTop < scrollTop) {
            scrollContainer.scrollTop = itemTop;
        } else if (itemBottom > scrollTop + containerHeight) {
            scrollContainer.scrollTop = itemBottom - containerHeight;
        }
    }

    // Bulk operations
    function selectAll() {
        selectedItems = new Set(items.map(item => item.id));
        dispatch('selectionChange', { selectedItems: Array.from(selectedItems) });
    }

    function selectNone() {
        selectedItems = new Set();
        dispatch('selectionChange', { selectedItems: [] });
    }

    function selectInverse() {
        const newSelection = new Set<string>();
        items.forEach(item => {
            if (!selectedItems.has(item.id)) {
                newSelection.add(item.id);
            }
        });
        selectedItems = newSelection;
        dispatch('selectionChange', { selectedItems: Array.from(selectedItems) });
    }

    // Export functions for parent component
    export { selectAll, selectNone, selectInverse };
</script>

<svelte:window
    on:mousemove={handleMouseMove}
    on:mouseup={handleMouseUp}
    on:keydown={handleKeyDown}
/>

<div
    bind:this={containerRef}
    class="virtual-grid-container"
    tabindex="0"
>
    <div
        bind:this={scrollContainer}
        class="scroll-container"
        on:mousedown={handleMouseDown}
    >
        <!-- Virtual container with full height -->
        <div
            class="virtual-container"
            style="height: {totalHeight}px;"
        >
            <!-- Visible items -->
            {#each visibleItems as { item, index, x, y, selected } (item.id)}
                <div
                    class="virtual-item"
                    style="transform: translate({x}px, {y}px); width: {itemWidth}px; height: {itemHeight}px;"
                >
                    <ThumbnailViewer
                        {item}
                        size="medium"
                        {selected}
                        on:click={handleItemClick}
                        on:open={(e) => dispatch('open', e.detail)}
                        on:select={(e) => handleItemClick(e)}
                        on:contextmenu={(e) => dispatch('contextmenu', e.detail)}
                        on:preview={(e) => dispatch('preview', e.detail)}
                        on:star={(e) => dispatch('star', e.detail)}
                        on:delete={(e) => dispatch('delete', e.detail)}
                        on:classify={(e) => dispatch('classify', e.detail)}
                        on:findSimilar={(e) => dispatch('findSimilar', e.detail)}
                        on:showInFolder={(e) => dispatch('showInFolder', e.detail)}
                    />
                </div>
            {/each}

            <!-- Selection box -->
            {#if isSelecting}
                <div
                    class="selection-box"
                    style="
                        left: {selectionBox.x}px;
                        top: {selectionBox.y}px;
                        width: {selectionBox.width}px;
                        height: {selectionBox.height}px;
                    "
                ></div>
            {/if}

            <!-- Loading indicator -->
            {#if loading}
                <div class="loading-indicator">
                    <div class="loading-spinner"></div>
                    <div class="loading-text">Loading more images...</div>
                </div>
            {/if}

            <!-- Empty state -->
            {#if items.length === 0 && !loading}
                <div class="empty-state">
                    <div class="empty-icon">📷</div>
                    <div class="empty-title">No images found</div>
                    <div class="empty-description">
                        Start a scan to discover images in your folders
                    </div>
                </div>
            {/if}
        </div>
    </div>

    <!-- Stats bar -->
    <div class="stats-bar">
        <div class="stats-left">
            {items.length} items
            {#if selectedItems.size > 0}
                • {selectedItems.size} selected
            {/if}
        </div>
        <div class="stats-right">
            {startRow + 1}-{endRow + 1} of {totalRows} rows visible
        </div>
    </div>
</div>

<style>
    .virtual-grid-container {
        position: relative;
        height: 100%;
        display: flex;
        flex-direction: column;
        background: var(--surface-background);
    }

    .virtual-grid-container:focus {
        outline: none;
    }

    .scroll-container {
        flex: 1;
        overflow: auto;
        position: relative;
    }

    .virtual-container {
        position: relative;
        width: 100%;
    }

    .virtual-item {
        position: absolute;
        top: 0;
        left: 0;
    }

    .selection-box {
        position: absolute;
        border: 2px solid var(--primary-500);
        background: rgba(var(--primary-500-rgb), 0.1);
        z-index: 1000;
        pointer-events: none;
    }

    .loading-indicator {
        position: absolute;
        bottom: 20px;
        left: 50%;
        transform: translateX(-50%);
        display: flex;
        align-items: center;
        gap: 12px;
        padding: 12px 20px;
        background: var(--surface-1);
        border: 1px solid var(--surface-200);
        border-radius: var(--radius-lg);
        box-shadow: var(--shadow-md);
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

    .loading-text {
        font-size: var(--text-sm);
        color: var(--text-secondary);
    }

    .empty-state {
        position: absolute;
        top: 50%;
        left: 50%;
        transform: translate(-50%, -50%);
        text-align: center;
        color: var(--text-secondary);
    }

    .empty-icon {
        font-size: 4rem;
        margin-bottom: 1rem;
        opacity: 0.5;
    }

    .empty-title {
        font-size: var(--text-xl);
        font-weight: 600;
        margin-bottom: 0.5rem;
        color: var(--text-primary);
    }

    .empty-description {
        font-size: var(--text-sm);
        color: var(--text-tertiary);
    }

    .stats-bar {
        display: flex;
        justify-content: space-between;
        align-items: center;
        padding: 8px 16px;
        background: var(--surface-1);
        border-top: 1px solid var(--surface-200);
        font-size: var(--text-xs);
        color: var(--text-secondary);
        flex-shrink: 0;
    }

    .stats-left, .stats-right {
        display: flex;
        align-items: center;
    }

    /* Responsive adjustments */
    @media (max-width: 768px) {
        .stats-bar {
            font-size: 11px;
            padding: 6px 12px;
        }

        .empty-icon {
            font-size: 3rem;
        }

        .empty-title {
            font-size: var(--text-lg);
        }
    }
</style>