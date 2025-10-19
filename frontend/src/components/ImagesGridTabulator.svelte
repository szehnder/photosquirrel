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
            width: 80,
            headerSort: false,
            formatter: (cell) => {
                const imageId = cell.getValue();
                const isSelected = selectedImages.has(imageId);
                return `
                    <div style="display: flex; align-items: center; justify-content: center;">
                        <button
                            class="toggle-button ${isSelected ? 'selected' : 'unselected'}"
                            data-image-id="${imageId}"
                        >
                            ${isSelected ? '✓' : '○'}
                        </button>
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
            title: 'Path',
            field: 'file_path',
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
                layout: 'fitData',
                pagination: false,
                maxHeight: '600px',
                selectable: false,
                rowClick: (e, row) => {
                    const target = e.target as HTMLElement;

                    // Handle toggle button
                    if (target.classList.contains('toggle-button')) {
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
                }
            });

            tabulator.on('tableBuilt', () => {
                isInitialized = true;
                if (filteredImages && filteredImages.length > 0) {
                    tabulator.setData(filteredImages);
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

<div class="space-y-2">
    <div class="flex justify-between items-center">
        <div class="flex flex-col gap-1">
            <h2 class="text-xl font-semibold">Images in Scan</h2>
            <div class="text-sm text-gray-600 dark:text-gray-400">
                {classifiedCount} classified • {unclassifiedCount} unclassified • {images.length} total
                {#if showOnlyUnclassified}
                    (showing {filteredImages.length} unclassified)
                {/if}
            </div>
        </div>
        <div class="flex items-center gap-4">
            <label class="flex items-center gap-2 text-sm">
                <input
                    type="checkbox"
                    bind:checked={showOnlyUnclassified}
                    class="checkbox"
                />
                Show only unclassified
            </label>
            <button
                class="btn btn-sm variant-outline-secondary"
                on:click={handleSelectAll}
            >
                {selectedCount === filteredImages.length && filteredImages.length > 0 ? 'Deselect All' : 'Select All'}
            </button>
            {#if selectedCount > 0}
                <span class="text-sm text-gray-600 dark:text-gray-400">
                    {selectedCount} of {filteredImages.length} selected
                </span>
                <button
                    class="btn btn-sm variant-filled-primary"
                    on:click={handleClassifySelected}
                >
                    Classify {selectedCount} Image{selectedCount === 1 ? '' : 's'}
                </button>
            {:else}
                <span class="text-sm text-gray-500 italic">
                    Select images to classify them
                </span>
            {/if}
        </div>
    </div>

    <div bind:this={tableContainer} class="images-grid-tabulator"></div>
</div>

<style>
    :global(.checkbox) {
        width: 16px;
        height: 16px;
        cursor: pointer;
    }

    :global(.toggle-button) {
        width: 32px;
        height: 32px;
        border-radius: 50%;
        border: 2px solid #d1d5db;
        background: white;
        cursor: pointer;
        display: flex;
        align-items: center;
        justify-content: center;
        font-size: 16px;
        font-weight: bold;
        transition: all 0.2s ease;
        user-select: none;
    }

    :global(.toggle-button:hover) {
        border-color: #3b82f6;
        transform: scale(1.1);
    }

    :global(.toggle-button.unselected) {
        color: #9ca3af;
        border-color: #d1d5db;
        background: white;
    }

    :global(.toggle-button.selected) {
        color: white;
        background: #3b82f6;
        border-color: #3b82f6;
    }

    :global(.dark .toggle-button.unselected) {
        background: #374151;
        border-color: #6b7280;
        color: #9ca3af;
    }

    :global(.dark .toggle-button.selected) {
        background: #3b82f6;
        border-color: #3b82f6;
        color: white;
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

    :global(.images-grid-tabulator .tabulator-tableholder) {
        background-color: white !important;
    }

    :global(.dark-theme .images-grid-tabulator .tabulator-tableholder) {
        background-color: #111827 !important;
    }

    :global(.images-grid-tabulator .tabulator-row:hover) {
        background-color: #f9fafb !important;
        cursor: pointer;
    }

    :global(.dark-theme .images-grid-tabulator .tabulator-row:hover) {
        background-color: #1f2937 !important;
    }
</style>
