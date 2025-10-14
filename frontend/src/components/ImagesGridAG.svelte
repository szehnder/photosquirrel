<script lang="ts">
    import { onMount, onDestroy } from 'svelte';
    import { createGrid, ModuleRegistry, ClientSideRowModelModule } from 'ag-grid-enterprise';

    // Register the required modules
    ModuleRegistry.registerModules([ClientSideRowModelModule]);
    import type {
        ColDef,
        GridApi,
        GridOptions,
        SelectionChangedEvent,
        CellClickedEvent,
        RowClickedEvent
    } from 'ag-grid-enterprise';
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

    let showOnlyUnclassified = false;
    let selectedImages: models.ImageFile[] = [];
    let gridApi: GridApi;
    let gridContainer: HTMLElement;

    // Filter images based on classification status
    $: filteredImages = showOnlyUnclassified
        ? images.filter(img => !img.classification || img.classification.trim() === '')
        : images;

    // Update the count displays
    $: classifiedCount = images.filter(img => img.classification && img.classification.trim() !== '').length;
    $: unclassifiedCount = images.length - classifiedCount;
    $: selectedCount = selectedImages.length;
    $: selectedIds = selectedImages.map(img => img.ID);

    // Column definitions for AG-Grid (reactive to selectedImages changes)
    $: columnDefs = [
        {
            headerName: '☐',
            field: 'selected',
            width: 60,
            maxWidth: 60,
            resizable: false,
            sortable: false,
            suppressMenu: true,
            pinned: 'left',
            cellRenderer: (params: any) => {
                const isSelected = selectedImages.some(img => img.ID === params.data.ID);
                return `
                    <div class="custom-checkbox-cell">
                        <input
                            type="checkbox"
                            class="custom-checkbox"
                            ${isSelected ? 'checked' : ''}
                            data-image-id="${params.data.ID}"
                        />
                    </div>
                `;
            }
        },
        {
            headerName: 'Filename',
            field: 'filename',
            sortable: true,
            filter: true,
            flex: 2,
            cellClass: 'cursor-pointer'
        },
        {
            headerName: 'Path',
            field: 'file_path',
            sortable: true,
            filter: true,
            flex: 3,
            cellClass: 'cursor-pointer'
        },
        {
            headerName: 'Size',
            field: 'file_size',
            sortable: true,
            width: 120,
            cellRenderer: (params: any) => formatFileSize(params.value),
            cellClass: 'cursor-pointer'
        },
        {
            headerName: 'Extension',
            field: 'extension',
            sortable: true,
            width: 100,
            cellClass: 'cursor-pointer'
        },
        {
            headerName: 'Classification',
            field: 'classification',
            sortable: true,
            filter: true,
            flex: 2,
            cellRenderer: (params: any) => {
                const classification = params.value;
                const hasClassification = classification && classification.trim() !== '';
                const imageId = params.data.ID;

                if (hasClassification) {
                    return `
                        <div class="flex items-center gap-2">
                            <span class="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium bg-green-100 text-green-800 dark:bg-green-900 dark:text-green-300">
                                ✓ ${formatClassification(classification)}
                            </span>
                            <button class="text-xs text-blue-600 hover:text-blue-800 dark:text-blue-400 dark:hover:text-blue-300 reclassify-btn" data-image-id="${imageId}">
                                Reclassify
                            </button>
                        </div>
                    `;
                } else {
                    return `
                        <span class="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium bg-gray-100 text-gray-600 dark:bg-gray-800 dark:text-gray-400">
                            Not classified
                        </span>
                    `;
                }
            },
            cellClass: 'cursor-pointer'
        },
        {
            headerName: 'Date Modified',
            field: 'modified_at',
            sortable: true,
            width: 180,
            cellRenderer: (params: any) => formatDate(params.value),
            cellClass: 'cursor-pointer'
        }
    ];

    // Grid options
    let gridOptions: GridOptions;

    function formatDate(dateStr: string): string {
        try {
            const date = new Date(dateStr);
            if (isNaN(date.getTime())) {
                return 'Invalid date';
            }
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


    function handleCellClicked(event: CellClickedEvent) {
        const target = event.event?.target as HTMLElement;

        // Handle custom checkbox clicks
        if (target?.classList.contains('custom-checkbox')) {
            const imageId = parseInt(target.getAttribute('data-image-id') || '0');
            if (imageId > 0) {
                toggleImageSelection(imageId);
            } else if (target.classList.contains('header-checkbox')) {
                handleSelectAll();
            }
            return;
        }

        // Handle reclassify button clicks
        if (target?.classList.contains('reclassify-btn')) {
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
    }

    function toggleImageSelection(imageId: number) {
        const image = images.find(img => img.ID === imageId);
        if (!image) return;

        const isSelected = selectedImages.some(img => img.ID === imageId);
        if (isSelected) {
            selectedImages = selectedImages.filter(img => img.ID !== imageId);
        } else {
            selectedImages = [...selectedImages, image];
        }

        // Force grid to refresh to update checkbox states
        if (gridApi && gridApi.refreshCells) {
            setTimeout(() => {
                try {
                    gridApi.refreshCells({ force: true });
                } catch (error) {
                    console.warn('Grid refresh failed, trying alternative method:', error);
                    // Fallback: redraw rows instead of refreshCells
                    gridApi.redrawRows();
                }
            }, 10);
        }
    }

    function handleRowClicked(event: RowClickedEvent) {
        // Only trigger image click if not clicking on checkbox or reclassify button
        const target = event.event?.target as HTMLElement;
        if (target?.closest('.ag-selection-checkbox') ||
            target?.classList.contains('reclassify-btn') ||
            target?.classList.contains('custom-checkbox') ||
            target?.closest('.custom-checkbox-cell')) {
            return;
        }

        onImageClick(event.data);
    }

    function handleHeaderClicked(event: any) {
        // Check if this is the selection column header
        if (event.column && event.column.colId === 'selected') {
            handleSelectAll();
        }
    }

    function handleSelectAll() {
        try {
            if (selectedCount === filteredImages.length && filteredImages.length > 0) {
                selectedImages = [];
                console.log('Deselected all rows');
            } else {
                selectedImages = [...filteredImages];
                console.log('Selected all rows');
            }

            // Force grid to refresh to update checkbox states
            if (gridApi && gridApi.refreshCells) {
                setTimeout(() => {
                    try {
                        gridApi.refreshCells({ force: true });
                    } catch (error) {
                        console.warn('Grid refresh failed, trying alternative method:', error);
                        gridApi.redrawRows();
                    }
                }, 10);
            }
        } catch (error) {
            console.error('Error in handleSelectAll:', error);
        }
    }

    async function handleClassifySelected() {
        if (selectedCount === 0) return;

        // Show confirmation for large batches
        if (selectedCount > 50) {
            const confirmed = confirm(
                `You are about to classify ${selectedCount} images. This may take a while and use API credits. Are you sure you want to continue?`
            );
            if (!confirmed) return;
        }

        onClassifySelected(selectedIds);
    }

    onMount(() => {
        try {
            console.log('AG-Grid onMount - Initial images:', images.length);

            // Initialize grid options
            gridOptions = {
                columnDefs,
                rowData: [],  // Start with empty data, will be set by reactive statement
                suppressRowClickSelection: true,
                pagination: true,
                paginationPageSize: pageSize,
                domLayout: 'normal',
                animateRows: true,
                enableCellTextSelection: true,
                defaultColDef: {
                    resizable: true,
                    sortable: true,
                    filter: false
                },
                onCellClicked: handleCellClicked,
                onRowClicked: handleRowClicked,
                onColumnHeaderClicked: handleHeaderClicked,
                getRowId: (params) => params.data.ID?.toString() || 'unknown',
                headerHeight: 42,
                rowHeight: 42
            };

            const gridResponse = createGrid(gridContainer, gridOptions);
            console.log('AG-Grid createGrid response:', gridResponse);
            console.log('AG-Grid response type:', typeof gridResponse);
            console.log('AG-Grid response keys:', gridResponse ? Object.keys(gridResponse) : 'none');

            // Try multiple ways to get the API
            if (gridResponse && gridResponse.api) {
                gridApi = gridResponse.api;
                console.log('AG-Grid API initialized successfully (response.api)');
            } else if (gridResponse && typeof gridResponse.setGridOption === 'function') {
                gridApi = gridResponse;
                console.log('AG-Grid API initialized successfully (direct response)');
            } else if (gridOptions.api) {
                gridApi = gridOptions.api;
                console.log('AG-Grid API initialized successfully (gridOptions.api)');
            } else {
                console.error('AG-Grid API not found in any expected location');
                console.log('Trying to wait and check again...');

                // Try again after a short delay
                setTimeout(() => {
                    if (gridOptions.api) {
                        gridApi = gridOptions.api;
                        console.log('AG-Grid API found on retry (gridOptions.api)');

                        // Force initial data load
                        if (images.length > 0) {
                            gridApi.setGridOption('rowData', filteredImages);
                            console.log('Initial data loaded on retry');
                        }
                    } else {
                        console.error('AG-Grid API still not found after retry');
                    }
                }, 100);
            }
        } catch (error) {
            console.error('Error creating AG-Grid:', error);
        }
    });

    onDestroy(() => {
        if (gridApi) {
            gridApi.destroy();
        }
    });

    // Update grid data when images change
    $: if (gridApi) {
        try {
            console.log('AG-Grid reactive update triggered:', {
                hasGridApi: !!gridApi,
                imagesLength: images.length,
                filteredLength: filteredImages.length,
                showOnlyUnclassified,
                sampleImage: images[0] ? {
                    ID: images[0].ID,
                    filename: images[0].filename,
                    file_path: images[0].file_path
                } : null
            });

            if (images.length > 0) {
                console.log('Setting grid data with', filteredImages.length, 'filtered images');
                gridApi.setGridOption('rowData', filteredImages);

                // Force grid to refresh
                setTimeout(() => {
                    if (gridApi) {
                        if (gridApi.refreshCells) {
                            try {
                                gridApi.refreshCells();
                            } catch (error) {
                                console.warn('Grid refresh failed:', error);
                                gridApi.redrawRows();
                            }
                        }
                        console.log('Grid refreshed');
                    }
                }, 100);
            } else {
                console.log('No images to display, setting empty data');
                gridApi.setGridOption('rowData', []);
            }
        } catch (error) {
            console.error('Error updating grid data:', error);
        }
    } else {
        console.log('AG-Grid reactive update skipped - no gridApi or no images:', {
            hasGridApi: !!gridApi,
            imagesLength: images.length
        });
    }

    // Update grid data when filter changes
    $: if (gridApi && (showOnlyUnclassified !== undefined)) {
        try {
            gridApi.setGridOption('rowData', filteredImages);
        } catch (error) {
            console.error('Error updating filtered data:', error);
        }
    }

    // Update grid page size when pageSize changes
    $: if (gridApi && pageSize) {
        try {
            gridApi.paginationSetPageSize(pageSize);
        } catch (error) {
            console.error('Error updating page size:', error);
        }
    }

    // Update column definitions when selectedImages changes
    $: if (gridApi && columnDefs) {
        try {
            gridApi.setGridOption('columnDefs', columnDefs);
        } catch (error) {
            console.error('Error updating column definitions:', error);
        }
    }
</script>

<div class="images-grid-wrapper">
    <!-- Header Section -->
    <div class="grid-header">
        <div class="header-title">
            <h2 class="images-title">Images in Scan</h2>
            <div class="images-stats">
                <span class="stat-item">{classifiedCount} classified</span>
                <span class="stat-separator">•</span>
                <span class="stat-item">{unclassifiedCount} unclassified</span>
                <span class="stat-separator">•</span>
                <span class="stat-item">{images.length} total</span>
                {#if showOnlyUnclassified}
                    <span class="stat-filter">(showing {filteredImages.length} unclassified)</span>
                {/if}
            </div>
        </div>

        <!-- Controls Section -->
        <div class="grid-controls">
            <label class="filter-checkbox">
                <input
                    type="checkbox"
                    bind:checked={showOnlyUnclassified}
                />
                <span>Show only unclassified</span>
            </label>

            <button
                class="control-button select-all"
                on:click={handleSelectAll}
            >
                {selectedCount === filteredImages.length && filteredImages.length > 0 ? 'Deselect All' : 'Select All'}
            </button>

            {#if selectedCount > 0}
                <span class="selection-count">
                    {selectedCount} of {filteredImages.length} selected
                </span>
                <button
                    class="control-button classify-button"
                    on:click={handleClassifySelected}
                >
                    Classify {selectedCount} Image{selectedCount === 1 ? '' : 's'}
                </button>
            {:else}
                <span class="selection-hint">
                    Select images to classify them
                </span>
            {/if}
        </div>
    </div>

    <!-- Grid Container -->
    <div
        bind:this={gridContainer}
        class="ag-theme-alpine grid-container"
    ></div>
</div>

<style>
    .images-grid-wrapper {
        display: flex;
        flex-direction: column;
        gap: 1rem;
    }

    .grid-header {
        display: flex;
        flex-direction: column;
        gap: 1rem;
        padding: 1rem;
        background-color: var(--color-bg-2, #f5f5f5);
        border-radius: 0.5rem;
        border: 1px solid var(--color-border, #e5e7eb);
    }

    :global(.dark-theme) .grid-header {
        background-color: #2d2d2d;
        border-color: #404040;
    }

    .header-title {
        display: flex;
        flex-direction: column;
        gap: 0.5rem;
    }

    .images-title {
        margin: 0;
        font-size: 1.25rem;
        font-weight: 600;
        color: var(--color-text, #1f2937);
    }

    :global(.dark-theme) .images-title {
        color: #e5e7eb;
    }

    .images-stats {
        display: flex;
        align-items: center;
        gap: 0.5rem;
        flex-wrap: wrap;
        font-size: 0.875rem;
        color: #6b7280;
    }

    :global(.dark-theme) .images-stats {
        color: #9ca3af;
    }

    .stat-item {
        font-weight: 500;
    }

    .stat-separator {
        color: #d1d5db;
    }

    :global(.dark-theme) .stat-separator {
        color: #6b7280;
    }

    .stat-filter {
        color: #3b82f6;
        font-style: italic;
    }

    :global(.dark-theme) .stat-filter {
        color: #60a5fa;
    }

    .grid-controls {
        display: flex;
        align-items: center;
        gap: 0.75rem;
        flex-wrap: wrap;
    }

    .filter-checkbox {
        display: flex;
        align-items: center;
        gap: 0.5rem;
        font-size: 0.875rem;
        cursor: pointer;
        color: var(--color-text, #1f2937);
    }

    :global(.dark-theme) .filter-checkbox {
        color: #e5e7eb;
    }

    .filter-checkbox input[type="checkbox"] {
        width: 1rem;
        height: 1rem;
        cursor: pointer;
        accent-color: #3b82f6;
    }

    .control-button {
        padding: 0.5rem 1rem;
        border-radius: 0.375rem;
        font-size: 0.875rem;
        font-weight: 500;
        cursor: pointer;
        transition: all 0.2s ease;
        border: 1px solid;
        white-space: nowrap;
    }

    .select-all {
        background-color: white;
        border-color: #d1d5db;
        color: #374151;
    }

    .select-all:hover {
        background-color: #f9fafb;
        border-color: #9ca3af;
    }

    :global(.dark-theme) .select-all {
        background-color: #374151;
        border-color: #4b5563;
        color: #e5e7eb;
    }

    :global(.dark-theme) .select-all:hover {
        background-color: #4b5563;
        border-color: #6b7280;
    }

    .classify-button {
        background: linear-gradient(135deg, #3b82f6, #2563eb);
        border-color: transparent;
        color: white;
        box-shadow: 0 2px 4px rgba(59, 130, 246, 0.2);
    }

    .classify-button:hover {
        background: linear-gradient(135deg, #2563eb, #1d4ed8);
        box-shadow: 0 4px 8px rgba(59, 130, 246, 0.3);
    }

    .selection-count {
        font-size: 0.875rem;
        color: #6b7280;
        font-weight: 500;
    }

    :global(.dark-theme) .selection-count {
        color: #9ca3af;
    }

    .selection-hint {
        font-size: 0.875rem;
        color: #9ca3af;
        font-style: italic;
    }

    :global(.dark-theme) .selection-hint {
        color: #6b7280;
    }

    .grid-container {
        height: 600px;
        width: 100%;
    }

    /* AG-Grid Theme Customization */
    :global(.ag-theme-alpine) {
        --ag-grid-size: 4px;
        --ag-list-size: 4px;
        --ag-row-height: 42px;
        --ag-header-height: 42px;
        --ag-font-size: 14px;
        --ag-font-family: inherit;
    }

    :global(.ag-theme-alpine .ag-header) {
        background-color: #f9fafb;
        border-bottom: 1px solid #e5e7eb;
    }

    :global(.dark-theme .ag-theme-alpine .ag-header) {
        background-color: #1f2937;
        border-bottom: 1px solid #4b5563;
        color: #e5e7eb;
    }

    :global(.ag-theme-alpine .ag-row) {
        border-bottom: 1px solid #f3f4f6;
    }

    :global(.dark-theme .ag-theme-alpine .ag-row) {
        background-color: #111827;
        border-bottom: 1px solid #374151;
        color: #e5e7eb;
    }

    :global(.ag-theme-alpine .ag-row:hover) {
        background-color: #f9fafb;
    }

    :global(.dark-theme .ag-theme-alpine .ag-row:hover) {
        background-color: #1f2937;
    }

    :global(.ag-theme-alpine .ag-row-selected) {
        background-color: #eff6ff !important;
    }

    :global(.dark-theme .ag-theme-alpine .ag-row-selected) {
        background-color: #1e3a8a !important;
    }

    /* Custom checkbox styles */
    :global(.custom-checkbox-cell) {
        display: flex;
        align-items: center;
        justify-content: center;
        height: 100%;
        width: 100%;
    }

    :global(.custom-checkbox) {
        width: 16px;
        height: 16px;
        cursor: pointer;
        accent-color: #3b82f6;
    }

    :global(.custom-checkbox:hover) {
        transform: scale(1.1);
    }

    /* Responsive Design */
    @media (max-width: 768px) {
        .grid-controls {
            flex-direction: column;
            align-items: flex-start;
            gap: 0.5rem;
        }

        .control-button {
            width: 100%;
        }
    }
</style>