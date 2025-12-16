<script lang="ts">
    import { onMount, onDestroy } from 'svelte';
    import { TabulatorFull as Tabulator } from 'tabulator-tables';
    import 'tabulator-tables/dist/css/tabulator.min.css';
    import type { ColumnDefinition } from 'tabulator-tables';
    import { models } from '../../wailsjs/go/models';

    export let images: models.ImageFile[] = [];
    export let currentPage = 1;
    export let pageSize = 20;
    export let sortBy = 'filename';
    export let sortOrder: 'asc' | 'desc' = 'asc';

    export let onPageChange: (page: number) => void;
    export let onSort: (field: string) => void;
    export let onImageClick: (image: models.ImageFile) => void = () => {};
    export let onClassifySelected: (imageIds: number[]) => void = () => {};
    export let onReclassifyImage: (imageId: number) => void = () => {};
    export let onShowAIGuide: () => void = () => {};

    let tabulator: Tabulator;
    let tableContainer: HTMLElement;
    let showOnlyUnclassified = false;
    let selectedImages: Set<number> = new Set();
    let isInitialized = false;

    $: selectedIds = Array.from(selectedImages);
    $: selectedCount = selectedIds.length;

    $: filteredImages = showOnlyUnclassified
        ? images.filter(img => !img.classification || img.classification.trim() === '')
        : images;

    $: classifiedCount = images.filter(img => img.classification && img.classification.trim() !== '').length;
    $: unclassifiedCount = images.length - classifiedCount;

    // Clean up selections when filtering changes
    $: {
        if (showOnlyUnclassified || !showOnlyUnclassified) {
            const visibleImageIds = new Set(filteredImages.map(img => img.ID));
            selectedImages = new Set([...selectedImages].filter(id => visibleImageIds.has(id)));
        }
    }

    function formatDate(dateStr: string): string {
        try {
            const date = new Date(dateStr);
            if (isNaN(date.getTime())) return 'Invalid date';
            return `${date.toLocaleDateString()} at ${date.toLocaleTimeString()}`;
        } catch (e) {
            return 'Invalid date';
        }
    }

    function formatFileSize(bytes: number): string {
        if (bytes < 1024) return bytes + ' B';
        if (bytes < 1024 * 1024) return (bytes / 1024).toFixed(1) + ' KB';
        if (bytes < 1024 * 1024 * 1024) return (bytes / (1024 * 1024)).toFixed(1) + ' MB';
        return (bytes / (1024 * 1024 * 1024)).toFixed(1) + ' GB';
    }

    function formatClassification(classification: string | null | undefined): string {
        if (!classification) return 'Not classified';
        return classification.split(',').map(cat => cat.trim()).join(', ');
    }

    function toggleSelection(imageId: number) {
        if (selectedImages.has(imageId)) {
            selectedImages.delete(imageId);
        } else {
            selectedImages.add(imageId);
        }
        selectedImages = selectedImages;
        if (tabulator) {
            tabulator.redraw();
        }
    }

    function handleSelectAll() {
        if (selectedCount === filteredImages.length && filteredImages.length > 0) {
            filteredImages.forEach(img => selectedImages.delete(img.ID));
        } else {
            filteredImages.forEach(img => selectedImages.add(img.ID));
        }
        selectedImages = selectedImages;
        if (tabulator) {
            tabulator.redraw();
        }
    }

    async function handleClassifySelected() {
        if (selectedCount === 0) return;

        if (selectedCount > 50) {
            const confirmed = confirm(
                `You are about to classify ${selectedCount} images. This may take a while and use API credits. Are you sure you want to continue?`
            );
            if (!confirmed) return;
        }

        onClassifySelected(selectedIds);
    }

    const columns: ColumnDefinition[] = [
        {
            title: 'Select',
            field: 'ID',
            width: 70,
            headerSort: false,
            formatter: (cell) => {
                const imageId = cell.getValue();
                const isSelected = selectedImages.has(imageId);
                return `
                    <div style="display: flex; align-items: center; justify-content: center;">
                        <input
                            type="checkbox"
                            class="row-checkbox"
                            data-image-id="${imageId}"
                            ${isSelected ? 'checked' : ''}
                        />
                    </div>
                `;
            }
        },
        {
            title: 'Filename',
            field: 'filename',
            headerSort: true
        },
        {
            title: 'Size',
            field: 'file_size',
            width: 100,
            headerSort: true,
            formatter: (cell) => formatFileSize(cell.getValue())
        },
        {
            title: 'Extension',
            field: 'extension',
            width: 100,
            headerSort: true
        },
        {
            title: 'Classification',
            field: 'classification',
            width: 200,
            headerSort: true,
            formatter: (cell) => {
                const classification = cell.getValue();
                const imageId = cell.getRow().getData().ID;
                const hasClassification = classification && classification.trim() !== '';
                if (hasClassification) {
                    return `
                        <div style="display: flex; align-items: center; gap: 8px;">
                            <span style="display: inline-flex; align-items: center; padding: 2px 10px; border-radius: 9999px; font-size: 12px; font-weight: 500; background: #d1fae5; color: #065f46;">
                                ✓ ${formatClassification(classification)}
                            </span>
                            <button class="text-xs text-blue-600 hover:text-blue-800 reclassify-btn" data-image-id="${imageId}" style="cursor: pointer;">
                                Reclassify
                            </button>
                        </div>
                    `;
                } else {
                    return `
                        <span style="display: inline-flex; align-items: center; padding: 2px 10px; border-radius: 9999px; font-size: 12px; font-weight: 500; background: #f3f4f6; color: #4b5563;">
                            Not classified
                        </span>
                    `;
                }
            }
        },
        {
            title: 'Date Modified',
            field: 'modified_at',
            width: 200,
            headerSort: true,
            formatter: (cell) => formatDate(cell.getValue())
        }
    ];

    onMount(() => {
        if (!tableContainer) return;

        try {
            tabulator = new Tabulator(tableContainer, {
                data: [],
                columns: columns,
                layout: 'fitDataFill',
                pagination: true,
                paginationSize: 20,
                paginationSizeSelector: [10, 20, 50, 100],
                maxHeight: '600px',
                selectable: false
            });

            tabulator.on('tableBuilt', () => {
                isInitialized = true;
                if (filteredImages && filteredImages.length > 0) {
                    tabulator.setData(filteredImages);
                }
            });

            tabulator.on('rowClick', (e, row) => {
                const target = e.target as HTMLElement;

                // Handle checkbox
                if (target.classList.contains('row-checkbox')) {
                    const imageId = parseInt(target.getAttribute('data-image-id') || '0');
                    if (imageId > 0) {
                        toggleSelection(imageId);
                    }
                    return;
                }

                // Handle reclassify button
                if (target.classList.contains('reclassify-btn')) {
                    const imageId = parseInt(target.getAttribute('data-image-id') || '0');
                    if (imageId > 0) {
                        const confirmed = confirm(
                            'This image is already classified. Do you want to reclassify it? This may overwrite the existing classification.'
                        );
                        if (confirmed) {
                            onReclassifyImage(imageId);
                        }
                    }
                    return;
                }

                // Row click - don't trigger if clicking in select column
                const cell = target.closest('.tabulator-cell');
                if (cell && cell.getAttribute('tabulator-field') !== 'ID') {
                    const image = row.getData() as models.ImageFile;
                    onImageClick(image);
                }
            });

        } catch (error) {
            console.error('Error initializing Tabulator:', error);
        }
    });

    // Update table data when images or filter changes
    $: if (tabulator && isInitialized && filteredImages) {
        tabulator.setData(filteredImages);
    }

    onDestroy(() => {
        if (tabulator) {
            tabulator.destroy();
        }
    });
</script>

<div class="images-section">
    <!-- Header -->
    <div class="section-header">
        <div>
            <div class="title-row">
                <h2 class="section-title">All Images in Scan</h2>
                <button
                    class="info-button"
                    on:click={onShowAIGuide}
                    title="Learn about AI categorization"
                    aria-label="Learn about AI categorization"
                >
                    <svg class="info-icon" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
                        <circle cx="12" cy="12" r="10"/>
                        <path d="M12 16v-4M12 8h.01"/>
                    </svg>
                </button>
            </div>
            <div class="stats-line">
                <span class="stat-badge stat-success">{classifiedCount} classified</span>
                <span class="stat-badge stat-warning">{unclassifiedCount} unclassified</span>
                <span class="stat-badge stat-neutral">{images.length} total</span>
                {#if showOnlyUnclassified}
                    <span class="text-sm text-gray-600 dark:text-gray-400 ml-2">
                        (showing {filteredImages.length})
                    </span>
                {/if}
            </div>
        </div>
    </div>

    <!-- Filter and Actions Bar -->
    <div class="control-bar">
        <!-- Filter Section -->
        <div class="filter-group">
            <label class="filter-checkbox">
                <input
                    type="checkbox"
                    bind:checked={showOnlyUnclassified}
                    class="checkbox"
                />
                <span class="filter-label">Show unclassified only</span>
            </label>
        </div>

        <!-- Selection Actions -->
        <div class="action-group">
            <button
                class="action-button action-button-outline"
                on:click={handleSelectAll}
            >
                {selectedCount === filteredImages.length && filteredImages.length > 0 ? 'Deselect All' : 'Select All'}
            </button>

            <div class="selection-status">
                {#if selectedCount > 0}
                    <span class="selection-count">
                        {selectedCount} of {filteredImages.length} selected
                    </span>
                    <button
                        class="action-button action-button-primary"
                        on:click={handleClassifySelected}
                    >
                        <svg class="button-icon" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M7 7h.01M7 3h5c.512 0 1.024.195 1.414.586l7 7a2 2 0 010 2.828l-7 7a2 2 0 01-2.828 0l-7-7A1.994 1.994 0 013 12V7a4 4 0 014-4z"></path>
                        </svg>
                        Classify {selectedCount} Image{selectedCount === 1 ? '' : 's'}
                    </button>
                {:else}
                    <span class="selection-hint">
                        Select images to classify them
                    </span>
                {/if}
            </div>
        </div>
    </div>

    <div bind:this={tableContainer} class="images-grid-tabulator"></div>
</div>

<style>
    .images-section {
        display: flex;
        flex-direction: column;
        gap: 1rem;
    }

    /* Header Section */
    .section-header {
        margin-bottom: 0.5rem;
    }

    .title-row {
        display: flex;
        align-items: center;
        gap: 0.625rem;
        margin-bottom: 0.75rem;
    }

    .section-title {
        font-size: 1.5rem;
        font-weight: 600;
        color: #111827;
        margin: 0;
    }

    :global(.dark-theme) .section-title {
        color: #f9fafb;
    }

    .info-button {
        display: inline-flex;
        align-items: center;
        justify-content: center;
        width: 2rem;
        height: 2rem;
        padding: 0;
        background: #3b82f6;
        border: none;
        border-radius: 50%;
        cursor: pointer;
        transition: all 0.2s ease;
        flex-shrink: 0;
    }

    .info-button:hover {
        background: #2563eb;
        transform: scale(1.05);
    }

    .info-button:active {
        transform: scale(0.95);
    }

    .info-icon {
        width: 1.125rem;
        height: 1.125rem;
        stroke: white;
        stroke-width: 2.5;
    }

    .stats-line {
        display: flex;
        align-items: center;
        gap: 0.5rem;
        flex-wrap: wrap;
    }

    .stat-badge {
        display: inline-flex;
        align-items: center;
        padding: 0.25rem 0.75rem;
        border-radius: 9999px;
        font-size: 0.875rem;
        font-weight: 500;
        transition: all 0.2s ease;
    }

    .stat-success {
        background: #d1fae5;
        color: #065f46;
    }

    .stat-warning {
        background: #fef3c7;
        color: #92400e;
    }

    .stat-neutral {
        background: #e5e7eb;
        color: #374151;
    }

    :global(.dark-theme) .stat-success {
        background: #064e3b;
        color: #a7f3d0;
    }

    :global(.dark-theme) .stat-warning {
        background: #78350f;
        color: #fde68a;
    }

    :global(.dark-theme) .stat-neutral {
        background: #374151;
        color: #d1d5db;
    }

    /* Control Bar */
    .control-bar {
        display: flex;
        align-items: center;
        justify-content: space-between;
        gap: 1.5rem;
        padding: 1rem 1.25rem;
        background: linear-gradient(to bottom, #ffffff, #f9fafb);
        border: 1px solid #e5e7eb;
        border-radius: 0.75rem;
        box-shadow: 0 1px 3px 0 rgba(0, 0, 0, 0.1), 0 1px 2px -1px rgba(0, 0, 0, 0.1);
    }

    :global(.dark-theme) .control-bar {
        background: linear-gradient(to bottom, #1f2937, #111827);
        border-color: #374151;
        box-shadow: 0 1px 3px 0 rgba(0, 0, 0, 0.3), 0 1px 2px -1px rgba(0, 0, 0, 0.2);
    }

    /* Filter Group */
    .filter-group {
        display: flex;
        align-items: center;
    }

    .filter-checkbox {
        display: flex;
        align-items: center;
        gap: 0.625rem;
        cursor: pointer;
        user-select: none;
    }

    .filter-label {
        font-size: 0.9375rem;
        font-weight: 500;
        color: #374151;
    }

    :global(.dark-theme) .filter-label {
        color: #d1d5db;
    }

    :global(.checkbox) {
        width: 18px;
        height: 18px;
        cursor: pointer;
        accent-color: #3b82f6;
    }

    :global(.row-checkbox) {
        width: 18px;
        height: 18px;
        cursor: pointer;
        accent-color: #3b82f6;
    }

    /* Action Group */
    .action-group {
        display: flex;
        align-items: center;
        gap: 1rem;
    }

    .action-button {
        display: inline-flex;
        align-items: center;
        gap: 0.5rem;
        padding: 0.5rem 1rem;
        font-size: 0.875rem;
        font-weight: 500;
        border-radius: 0.5rem;
        transition: all 0.2s ease;
        cursor: pointer;
        white-space: nowrap;
    }

    .action-button-outline {
        background: white;
        color: #374151;
        border: 1px solid #d1d5db;
    }

    .action-button-outline:hover {
        background: #f9fafb;
        border-color: #9ca3af;
    }

    :global(.dark-theme) .action-button-outline {
        background: #374151;
        color: #e5e7eb;
        border-color: #4b5563;
    }

    :global(.dark-theme) .action-button-outline:hover {
        background: #4b5563;
        border-color: #6b7280;
    }

    .action-button-primary {
        background: linear-gradient(to bottom, #3b82f6, #2563eb);
        color: white;
        border: 1px solid #2563eb;
        box-shadow: 0 1px 2px 0 rgba(0, 0, 0, 0.05);
    }

    .action-button-primary:hover {
        background: linear-gradient(to bottom, #2563eb, #1d4ed8);
        box-shadow: 0 4px 6px -1px rgba(0, 0, 0, 0.1), 0 2px 4px -2px rgba(0, 0, 0, 0.1);
        transform: translateY(-1px);
    }

    .action-button-primary:active {
        transform: translateY(0);
        box-shadow: 0 1px 2px 0 rgba(0, 0, 0, 0.05);
    }

    .button-icon {
        width: 1rem;
        height: 1rem;
    }

    /* Selection Status */
    .selection-status {
        display: flex;
        align-items: center;
        gap: 1rem;
    }

    .selection-count {
        font-size: 0.875rem;
        font-weight: 500;
        color: #374151;
        padding: 0.375rem 0.75rem;
        background: #f3f4f6;
        border-radius: 0.375rem;
    }

    :global(.dark-theme) .selection-count {
        color: #e5e7eb;
        background: #4b5563;
    }

    .selection-hint {
        font-size: 0.875rem;
        color: #9ca3af;
        font-style: italic;
    }

    :global(.dark-theme) .selection-hint {
        color: #6b7280;
    }

    /* Tabulator styling */
    :global(.images-grid-tabulator .tabulator) {
        border: 1px solid #e5e7eb;
        border-radius: 0.5rem;
        background: white;
    }

    :global(.dark-theme .images-grid-tabulator .tabulator) {
        border-color: #374151;
        background: #111827;
    }

    :global(.images-grid-tabulator .tabulator-header) {
        background-color: #f9fafb;
        border-bottom: 1px solid #e5e7eb;
    }

    :global(.dark-theme .images-grid-tabulator .tabulator-header) {
        background-color: #1f2937;
        border-bottom: 1px solid #374151;
    }

    :global(.images-grid-tabulator .tabulator-header .tabulator-col) {
        background-color: transparent;
        border-right: 1px solid #e5e7eb;
    }

    :global(.dark-theme .images-grid-tabulator .tabulator-header .tabulator-col) {
        border-right: 1px solid #374151;
        color: #e5e7eb;
    }

    :global(.images-grid-tabulator .tabulator-tableholder) {
        background-color: white !important;
    }

    :global(.dark-theme .images-grid-tabulator .tabulator-tableholder) {
        background-color: #111827 !important;
    }

    :global(.images-grid-tabulator .tabulator-row) {
        background-color: white;
        border-bottom: 1px solid #f3f4f6;
    }

    :global(.dark-theme .images-grid-tabulator .tabulator-row) {
        background-color: #111827;
        border-bottom: 1px solid #374151;
        color: #e5e7eb;
    }

    :global(.images-grid-tabulator .tabulator-row:hover) {
        background-color: #f9fafb !important;
        cursor: pointer;
    }

    :global(.dark-theme .images-grid-tabulator .tabulator-row:hover) {
        background-color: #1f2937 !important;
    }

    :global(.images-grid-tabulator .tabulator-cell) {
        border-right: 1px solid #f3f4f6;
    }

    :global(.dark-theme .images-grid-tabulator .tabulator-cell) {
        border-right: 1px solid #374151;
        color: #e5e7eb;
    }

    :global(.images-grid-tabulator .tabulator-footer) {
        background-color: #f9fafb;
        border-top: 1px solid #e5e7eb;
    }

    :global(.dark-theme .images-grid-tabulator .tabulator-footer) {
        background-color: #1f2937;
        border-top: 1px solid #374151;
        color: #e5e7eb;
    }

    :global(.dark-theme .images-grid-tabulator .tabulator-page) {
        color: #e5e7eb;
        background-color: transparent;
        border: 1px solid #374151;
    }

    :global(.dark-theme .images-grid-tabulator .tabulator-page.active) {
        background-color: #3b82f6;
        border-color: #3b82f6;
    }

    :global(.dark-theme .images-grid-tabulator .tabulator-page:hover) {
        background-color: #374151;
    }
</style>
